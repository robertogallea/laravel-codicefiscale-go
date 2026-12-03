package laravelcf_test

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
)

// datasetCopy copies the committed dataset to a temp path, as an app's
// storage would hold it.
func datasetCopy(t testing.TB) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("codicefiscale", "testdata", "places.json"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "places.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// logs collects what the application logs.
type logs struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *logs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *logs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// newApp boots an application with the package and the committed dataset.
func newApp(t testing.TB, pkg *laravelcf.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"CODICEFISCALE_DATASET_PATH": datasetCopy(t)}),
	}, with...)
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}}, with...).
		TravelTo(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC))
}

// messagesFor runs the rule over code in app's scope and returns the field's
// messages.
func messagesFor(t testing.TB, app *laraveltest.Client, r laravelcf.Rule, code any) []string {
	t.Helper()
	return validate(t, app.Context(), r, code)
}

func validate(t testing.TB, ctx context.Context, r laravelcf.Rule, code any) []string {
	t.Helper()
	input := struct{ CodiceFiscale any }{CodiceFiscale: code}
	failed, err := validation.Validate(ctx, &input, rule.Field(&input.CodiceFiscale, r))
	if err != nil {
		t.Fatal(err)
	}
	return failed.Messages("CodiceFiscale")
}

// captureLogs sets the application's logger to one writing into the returned
// collector.
func captureLogs() (*logs, laraveltest.Option) {
	l := &logs{}
	return l, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Logger = slog.New(slog.NewTextHandler(l, nil))
	})
}

func writeFile(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }
