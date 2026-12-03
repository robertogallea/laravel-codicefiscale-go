package laravelcf_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestWithoutADatasetTheAppBootsWarnsOnceAndEveryCodeIsUnknown(t *testing.T) {
	missing := t.TempDir() + "/places.json"
	l, capture := captureLogs()
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{laravelcf.New()}},
		laraveltest.Env(map[string]string{"CODICEFISCALE_DATASET_PATH": missing}), capture).
		TravelTo(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC))

	out := l.String()
	if n := strings.Count(out, "level=WARN"); n != 1 || !strings.Contains(out, "no birthplace dataset found") || !strings.Contains(out, missing) {
		t.Errorf("want one warning naming the dataset path, got:\n%s", out)
	}

	// Valid with a dataset (Roma H501).
	got := messagesFor(t, app, laravelcf.CodiceFiscale(), "RSSMRA95E05H501W")
	if !slices.Equal(got, []string{failures[3].english}) {
		t.Errorf("got %q, want %q", got, failures[3].english)
	}
}

func TestADatasetBootsWithoutAWarning(t *testing.T) {
	l, capture := captureLogs()
	newApp(t, laravelcf.New(), capture)

	if strings.Contains(l.String(), "level=WARN") {
		t.Errorf("unexpected warning:\n%s", l.String())
	}
}

func TestTheDatasetDefaultsToTheAppsStorage(t *testing.T) {
	pkg := laravelcf.New()
	laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}})

	cfg := pkg.Config()
	want := filepath.Join("storage", "app", "codicefiscale", "places.json")
	if !strings.HasSuffix(cfg.DatasetPath, want) || cfg.MaxAge != codicefiscale.DefaultMaxAge || cfg.Locale != laravelcf.English {
		t.Errorf("got %+v, want path %s, max age 120, locale en", cfg, want)
	}
}

func TestAnInvalidSettingStopsTheStartup(t *testing.T) {
	for name, value := range map[string]string{
		"CODICEFISCALE_LOCALE":  "fr",
		"CODICEFISCALE_MAX_AGE": "old",
	} {
		_, err := laravel.New(laravel.Options{
			Config:   laraveltest.Config(),
			Env:      config.NewEnv(map[string]string{name: value}),
			Packages: []laravel.Package{laravelcf.New()},
		})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s=%s: got %v, want an error naming the variable", name, value, err)
		}
	}
}

func TestACorruptDatasetStopsTheStartup(t *testing.T) {
	path := t.TempDir() + "/places.json"
	if err := writeFile(path, "not json"); err != nil {
		t.Fatal(err)
	}

	_, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(map[string]string{"CODICEFISCALE_DATASET_PATH": path}),
		Packages: []laravel.Package{laravelcf.New()},
	})

	if err == nil || !strings.Contains(err.Error(), "invalid birthplace dataset") {
		t.Errorf("got %v", err)
	}
}

// ADR-0016: the core's Date and the framework's convert into each other with
// a plain conversion, so a change to either struct breaks this build.
func TestTheFrameworkAndCoreDatesConvertIntoEachOther(t *testing.T) {
	framework := date.Date{Year: 2026, Month: time.December, Day: 3}

	core := codicefiscale.Date(framework)
	back := date.Date(core)

	if core.String() != "2026-12-03" || back != framework {
		t.Errorf("got %v and %v", core, back)
	}
}
