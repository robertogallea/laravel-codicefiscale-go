package laravelcf_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// roma is valid with the committed dataset (Roma H501).
const roma = "RSSMRA95E05H501W"

func isValid(t testing.TB, ctx interface {
	Context() context.Context
}, code string) bool {
	t.Helper()
	return len(validate(t, ctx.Context(), laravelcf.CodiceFiscale(), code)) == 0
}

// captureDefaultLogger collects what the package logs while a tick runs. The
// framework makes the application's logger the default slog logger only when
// the application runs (App.Run), which tests do not, so the test sets it.
// Tests that use it must not run in parallel.
func captureDefaultLogger(t testing.TB) *logs {
	t.Helper()
	l := &logs{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(l, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return l
}

// replaceDatasetOnDisk is what another process does when it updates the
// dataset: an atomic rename of a freshly written file.
func replaceDatasetOnDisk(t testing.TB, path string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("codicefiscale", "testdata", "places.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	next := path + ".next"
	if err := os.WriteFile(next, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, path); err != nil {
		t.Fatal(err)
	}
}

func TestADatasetThatAppearsOnDiskIsPickedUpByTheTickWithoutARestart(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path)
	if isValid(t, app, roma) {
		t.Fatal("Roma is known before any dataset exists")
	}

	replaceDatasetOnDisk(t, path)
	if err := app.Tick(laravelcf.ReloadTick); err != nil {
		t.Fatal(err)
	}

	if !isValid(t, app, roma) {
		t.Error("Roma is still unknown after the tick")
	}
}

func TestATickLeavesAnUnchangedDatasetsRepositoryInPlace(t *testing.T) {
	path := freshDatasetPath(t)
	replaceDatasetOnDisk(t, path)
	app := updateApp(t, path)
	pkg := laravelcf.From(app.Context())
	before := pkg.Repository()

	if err := app.Tick(laravelcf.ReloadTick); err != nil {
		t.Fatal(err)
	}
	if pkg.Repository() != before {
		t.Error("an unchanged file replaced the repository")
	}

	// The same records written again are a new file: a new inode.
	replaceDatasetOnDisk(t, path)
	if err := app.Tick(laravelcf.ReloadTick); err != nil {
		t.Fatal(err)
	}
	if pkg.Repository() == before {
		t.Error("a replaced file did not replace the repository")
	}
	code, err := codicefiscale.ParseBirthPlaceCode("H501")
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Eras(code)) == 0 {
		t.Error("the snapshot taken before is no longer intact")
	}
}

func TestAReplacementThatCannotBeLoadedKeepsTheCurrentDataAndWarnsOnce(t *testing.T) {
	path := freshDatasetPath(t)
	replaceDatasetOnDisk(t, path)
	l := captureDefaultLogger(t)
	app := updateApp(t, path)

	if err := os.WriteFile(path+".bad", []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".bad", path); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := app.Tick(laravelcf.ReloadTick); err != nil {
			t.Fatalf("a bad file is not a tick failure: %v", err)
		}
	}

	if !isValid(t, app, roma) {
		t.Error("the previous data no longer serves")
	}
	out := l.String()
	if n := strings.Count(out, "level=WARN"); n != 1 || !strings.Contains(out, "keeping the current birthplace data") {
		t.Errorf("want one warning, got:\n%s", out)
	}

	// The next good file is picked up again.
	replaceDatasetOnDisk(t, path)
	if err := app.Tick(laravelcf.ReloadTick); err != nil {
		t.Fatal(err)
	}
	if !isValid(t, app, roma) {
		t.Error("a good file after a bad one is not picked up")
	}
}

func TestAMissingDatasetFileKeepsTheCurrentData(t *testing.T) {
	path := freshDatasetPath(t)
	replaceDatasetOnDisk(t, path)
	app := updateApp(t, path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := app.Tick(laravelcf.ReloadTick); err != nil {
		t.Fatal(err)
	}

	if !isValid(t, app, roma) {
		t.Error("deleting the file dropped the data")
	}
}

func TestTheUpdateCommandSwapsTheRepositoryOfTheApplicationItRunsIn(t *testing.T) {
	path := freshDatasetPath(t)
	l := captureDefaultLogger(t)
	app := updateApp(t, path)
	serveFixtures(t, httpclienttest.New(app).PreventStrayRequests(), nil)
	if isValid(t, app, roma) {
		t.Fatal("Roma is known before the update")
	}

	app.Command("codice-fiscale:update-places").AssertSuccessful()
	// No tick, no restart.
	if !isValid(t, app, roma) {
		t.Error("Roma is still unknown after the update")
	}

	// The file the command wrote is the one being served: a tick leaves it be.
	if err := app.Tick(laravelcf.ReloadTick); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(l.String(), "reloaded the birthplace dataset") {
		t.Errorf("the tick reloaded a file the command had just written:\n%s", l.String())
	}
}

func TestAReloadIntervalOfZeroRegistersNoTick(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      config.NewEnv(map[string]string{"CODICEFISCALE_RELOAD_INTERVAL": "0"}),
		Packages: []laravel.Package{laravelcf.New()},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	for _, tick := range app.Ticks() {
		if tick.Name == laravelcf.ReloadTick {
			t.Error("the reload tick is registered")
		}
	}
}
