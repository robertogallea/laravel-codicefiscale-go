// Package laravelcf integrates the codicefiscale core with Laravel for Go.
//
// Add the package to Packages in bootstrap/app.go; the framework has no
// auto-discovery:
//
//	Packages: []laravel.Package{laravelcf.New()},
//
// It reads its settings from the environment (CODICEFISCALE_DATASET_PATH,
// CODICEFISCALE_MAX_AGE, CODICEFISCALE_LOCALE), loads the birthplace dataset
// once at boot, and offers the validation rule [CodiceFiscale]. It has no
// migrations and opens no database connection.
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
	"strconv"
	"strings"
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
	}
	for _, change := range p.options {
		change(&cfg)
	}
	if _, err := parseLocale(string(cfg.Locale)); err != nil {
		return fmt.Errorf("the locale %q %w", cfg.Locale, err)
	}
	p.cfg = cfg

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
