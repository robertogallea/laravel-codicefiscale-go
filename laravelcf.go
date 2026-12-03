// Package laravelcf integrates the codicefiscale core with Laravel for Go.
//
// Add the package to Packages in bootstrap/app.go; the framework has no
// auto-discovery:
//
//	Packages: []laravel.Package{laravelcf.New()},
//
// It reads its settings from the environment (CODICEFISCALE_DATASET_PATH,
// CODICEFISCALE_MAX_AGE, CODICEFISCALE_LOCALE, CODICEFISCALE_RELOAD_INTERVAL,
// CODICEFISCALE_RETRY_DELAY_MS and the CODICEFISCALE_SOURCE_* URLs), loads the
// birthplace dataset at boot, and offers the validation rule [CodiceFiscale].
// It has no migrations and opens no database connection, and it imports no
// database driver: the app picks its own (go.laravel.com/db/sqlite, ...).
//
// To store a codice fiscale, declare a model field of the core type; the
// package adds no column type. [codicefiscale.CodiceFiscale] is strict (an
// invalid stored value fails to load, NULL is an error), a pointer to it is a
// nullable column, and [codicefiscale.Lenient] reads an invalid or NULL value
// as not valid and never fails the row. All store the normalized form PHP
// stores.
//
//	type Person struct {
//		ID      int64
//		Tax    codicefiscale.CodiceFiscale
//		Spouse  *codicefiscale.CodiceFiscale
//		Legacy  codicefiscale.Lenient
//	}
//
// The command codice-fiscale:update-places downloads the sources and rebuilds
// the dataset; the package never schedules it. A tick ([ReloadTick]) notices
// a replaced dataset file and swaps in a freshly loaded repository, so a
// running server picks up new data without a restart.
//
// Without a dataset file the application still boots and logs a warning, and
// every codice fiscale then fails with unknown_birth_place, as in the PHP
// package.
package laravelcf

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	laravel "go.laravel.com"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// A Locale selects the language of the built-in validation messages.
type Locale string

const (
	// English is the default locale.
	English Locale = "en"
	// Italian selects the Italian messages.
	Italian Locale = "it"
)

func parseLocale(value string) (Locale, error) {
	switch Locale(strings.ToLower(strings.TrimSpace(value))) {
	case English:
		return English, nil
	case Italian:
		return Italian, nil
	}
	return "", errors.New("isn't a locale: use en or it")
}

func parseMaxAge(value string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 {
		return 0, errors.New("isn't a whole number of years")
	}
	return n, nil
}

func parseMillis(value string) (time.Duration, error) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 {
		return 0, errors.New("isn't a whole number of milliseconds")
	}
	return time.Duration(n) * time.Millisecond, nil
}

func parseSeconds(value string) (time.Duration, error) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 {
		return 0, errors.New("isn't a whole number of seconds")
	}
	return time.Duration(n) * time.Second, nil
}

// Sources are the URLs codice-fiscale:update-places downloads from. The
// defaults are the PHP package's.
type Sources struct {
	// Municipalities is ANPR's comuni archive CSV.
	// CODICEFISCALE_SOURCE_MUNICIPALITIES sets it.
	Municipalities string
	// SuppressedMunicipalities is ISTAT's suppressed-comuni report (Situas
	// report 128), fetched page by page.
	// CODICEFISCALE_SOURCE_SUPPRESSED_MUNICIPALITIES sets it.
	SuppressedMunicipalities string
	// Countries is MAECI's stati-esteri table (XLSX).
	// CODICEFISCALE_SOURCE_COUNTRIES sets it.
	Countries string
	// HistoricalCountries is ISTAT's historical foreign-countries report
	// (469). CODICEFISCALE_SOURCE_HISTORICAL_COUNTRIES sets it.
	HistoricalCountries string
}

// Config is the package's settings: the environment's values, then changed by
// the [Option]s given to [New].
type Config struct {
	// DatasetPath is the birthplace dataset file loaded at boot.
	// CODICEFISCALE_DATASET_PATH sets it; it defaults to
	// storage/app/codicefiscale/places.json.
	DatasetPath string
	// MaxAge is the maximum age, in whole years, a birth date may imply.
	// CODICEFISCALE_MAX_AGE sets it; it defaults to
	// [codicefiscale.DefaultMaxAge].
	MaxAge int
	// Locale is the language of the built-in messages.
	// CODICEFISCALE_LOCALE sets it (en or it); it defaults to [English].
	Locale Locale
	// Messages replaces built-in message templates, by key, in every locale.
	// A template may use :attribute. It is empty unless set in code.
	Messages map[MessageKey]string
	// Sources are the URLs the update command downloads from.
	Sources Sources
	// RetryDelay is how long the update command waits before it retries a
	// failed download; it makes three attempts in all.
	// CODICEFISCALE_RETRY_DELAY_MS sets it, in milliseconds; it defaults to
	// 2000, as in PHP.
	RetryDelay time.Duration
	// ReloadInterval is how often a running server or worker checks whether
	// the dataset file was replaced. CODICEFISCALE_RELOAD_INTERVAL sets it, in
	// seconds; it defaults to 10, and 0 turns the check off.
	ReloadInterval time.Duration
}

// An Option changes the settings the package read from the environment.
type Option func(cfg *Config)

// WithMessages overrides the built-in message of each key in messages. Any key
// not listed keeps its built-in text.
func WithMessages(messages map[MessageKey]string) Option {
	return func(cfg *Config) {
		for key, text := range messages {
			cfg.setMessage(key, text)
		}
	}
}

// WithMessage overrides the built-in message of one key.
func WithMessage(key MessageKey, template string) Option {
	return func(cfg *Config) { cfg.setMessage(key, template) }
}

func (c *Config) setMessage(key MessageKey, template string) {
	messages := make(map[MessageKey]string, len(c.Messages)+1)
	for k, v := range c.Messages {
		messages[k] = v
	}
	messages[key] = template
	c.Messages = messages
}

// Package is the Laravel package. It is also the service the rules reach
// through the context; see [From].
type Package struct {
	options []Option

	cfg  Config
	repo atomic.Pointer[codicefiscale.InMemoryBirthPlaceRepository]

	// seen is the stamp of the dataset file as it was when the served data was
	// loaded; seenMu guards it, never a lookup.
	seenMu sync.Mutex
	seen   os.FileInfo
}

// New returns the package to list in laravel.Options.Packages. Each option
// changes the settings read from the environment.
func New(opts ...Option) *Package {
	return &Package{options: opts}
}

// From returns the package that ctx's application installed. It panics if the
// application did not list the package.
func From(ctx context.Context) *Package {
	return laravel.ServicesOf[*Package](ctx)
}

// Config returns the package's settings.
func (p *Package) Config() Config { return p.cfg }

// Repository returns the birthplace repository: the dataset loaded at boot,
// or an empty one when there was no dataset file.
func (p *Package) Repository() codicefiscale.BirthPlaceRepository { return p.repo.Load() }

// Register implements [laravel.Package].
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		DatasetPath: env.String("CODICEFISCALE_DATASET_PATH", app.Config().App.StoragePath("app", "codicefiscale", "places.json")),
		MaxAge:      env.Value("CODICEFISCALE_MAX_AGE", codicefiscale.DefaultMaxAge, parseMaxAge),
		Locale:      env.Value("CODICEFISCALE_LOCALE", English, parseLocale),
		Sources: Sources{
			Municipalities:           env.String("CODICEFISCALE_SOURCE_MUNICIPALITIES", "https://www.anagrafenazionale.interno.it/wp-content/uploads/ANPR_archivio_comuni.csv"),
			SuppressedMunicipalities: env.String("CODICEFISCALE_SOURCE_SUPPRESSED_MUNICIPALITIES", "https://situas.istat.it/ShibO2Module/api/Report/Spool/1861-03-17/128"),
			Countries:                env.String("CODICEFISCALE_SOURCE_COUNTRIES", "https://www.anagrafenazionale.interno.it/wp-content/uploads/tabella_2_statiesteri.xlsx"),
			HistoricalCountries:      env.String("CODICEFISCALE_SOURCE_HISTORICAL_COUNTRIES", "https://situas-servizi.istat.it/publish/reportspooljson?pfun=469&pdata=01/01/1990"),
		},
		RetryDelay:     env.Value("CODICEFISCALE_RETRY_DELAY_MS", 2*time.Second, parseMillis),
		ReloadInterval: env.Value("CODICEFISCALE_RELOAD_INTERVAL", 10*time.Second, parseSeconds),
	}
	for _, change := range p.options {
		change(&cfg)
	}
	if _, err := parseLocale(string(cfg.Locale)); err != nil {
		return fmt.Errorf("the locale %q %w", cfg.Locale, err)
	}
	p.cfg = cfg

	// Stat before loading, so a replacement that lands during the load is
	// noticed by the next reload check.
	p.seen = stampOf(cfg.DatasetPath)
	dataset, err := codicefiscale.LoadDataset(cfg.DatasetPath)
	switch {
	case err == nil:
		p.repo.Store(dataset.Repository())
	case errors.Is(err, fs.ErrNotExist):
		p.repo.Store(codicefiscale.NewInMemoryBirthPlaceRepository(nil))
		warnWhenLoggerIsBuilt(app, cfg.DatasetPath)
	default:
		return fmt.Errorf("invalid birthplace dataset %s: %w", cfg.DatasetPath, err)
	}

	app.Services(p)
	app.Commands(&UpdatePlaces{})
	if cfg.ReloadInterval > 0 {
		app.Ticks(laravel.Tick{Name: ReloadTick, Every: cfg.ReloadInterval, Run: p.reloadIfChanged})
	}
	return nil
}

// warnWhenLoggerIsBuilt logs the missing-dataset warning to the application's
// logger. Register runs before the logger exists, and the framework has no
// boot hook, so the warning goes out when the logger is built.
func warnWhenLoggerIsBuilt(app *laravel.Registrar, path string) {
	app.LogHandler(func(next slog.Handler) slog.Handler {
		ctx := context.Background()
		if next.Enabled(ctx, slog.LevelWarn) {
			record := slog.NewRecord(time.Now(), slog.LevelWarn,
				"no birthplace dataset found, so every codice fiscale fails with `unknown_birth_place`; build the dataset with `codice-fiscale:update-places`", 0)
			record.AddAttrs(slog.String("path", path))
			_ = next.Handle(ctx, record)
		}
		return next
	})
}
