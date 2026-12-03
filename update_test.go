package laravelcf_test

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schedule"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
)

func fixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("codicefiscale", "testdata", "golden", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// freshDatasetPath is a dataset path whose directory does not exist yet, as on
// a first run on a new install.
func freshDatasetPath(t testing.TB) string {
	return filepath.Join(t.TempDir(), "codicefiscale", "places.json")
}

// updateApp boots an application whose dataset is at path, with retries that
// do not wait, the clock frozen on the day the committed dataset was built.
func updateApp(t testing.TB, path string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	with = append([]laraveltest.Option{laraveltest.Env(map[string]string{
		"CODICEFISCALE_DATASET_PATH":   path,
		"CODICEFISCALE_RETRY_DELAY_MS": "0",
	})}, with...)
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{laravelcf.New()}}, with...).
		TravelTo(time.Date(2026, 11, 16, 9, 30, 0, 0, time.UTC))
}

// pageQuery reads a numeric query parameter of a Situas request.
func pageQuery(t testing.TB, req *httpclienttest.Request, name string) int {
	t.Helper()
	u, err := url.Parse(req.URL)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(u.Query().Get(name))
	if err != nil {
		t.Fatalf("%s in %s: %v", name, req.URL, err)
	}
	return n
}

// istatPages serves ISTAT's suppressed-comuni fixture page by page, as the
// Situas endpoint does. Each page declares extraRows more rows than the report
// holds, as a report that lost some would.
func istatPages(t testing.TB, extraRows int) httpclienttest.Answer {
	var doc struct {
		Resultset []json.RawMessage `json:"resultset"`
	}
	if err := json.Unmarshal(fixture(t, "istat_comuni_soppressi_sample.json"), &doc); err != nil {
		t.Fatal(err)
	}
	rows := doc.Resultset
	return httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		size := pageQuery(t, req, "PageSize")
		start := min((pageQuery(t, req, "PageNum")-1)*size, len(rows))
		return httpclienttest.JSON(map[string]any{
			"label":     []any{},
			"totalRows": len(rows) + extraRows,
			"body":      rows[start:min(start+size, len(rows))],
		})
	})
}

// serveFixtures answers the four sources the way their upstreams do, from the
// PHP fixtures. Patterns already on fake answer first, so a test can break one
// source before calling it.
func serveFixtures(t testing.TB, fake *httpclienttest.Fake, pages httpclienttest.Answer) *httpclienttest.Fake {
	t.Helper()
	if pages == nil {
		pages = istatPages(t, 0)
	}
	return fake.
		Respond("ANPR_archivio_comuni.csv", httpclienttest.Text(string(fixture(t, "anpr_comuni_sample.csv")))).
		Respond("tabella_2_statiesteri.xlsx", httpclienttest.Text(string(fixture(t, "tabella_2_statiesteri_sample.xlsx")))).
		Respond("situas.istat.it/ShibO2Module/api/Report/Spool/*", pages).
		Respond("situas-servizi.istat.it/*pfun=469*", httpclienttest.Text(string(fixture(t, "istat_storico_paesi_esteri_sample.json"))))
}

func sentTo(fake *httpclienttest.Fake, needle string) int {
	n := 0
	for _, req := range fake.Sent() {
		if strings.Contains(req.URL, needle) {
			n++
		}
	}
	return n
}

func TestUpdatePlacesWritesTheCommittedDatasetAndReportsTheCounts(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path)
	serveFixtures(t, httpclienttest.New(app).PreventStrayRequests(), nil)

	app.Command("codice-fiscale:update-places").
		AssertSuccessful().
		AssertOutputContains("Wrote 563 domestic and 285 foreign birthplaces to " + path)

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("codicefiscale", "testdata", "places.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("the written dataset differs from the committed one (%d bytes, want %d)", len(got), len(want))
	}
}

// existingDataset puts a dataset file on disk, to prove a failed update leaves
// it alone, and returns its bytes.
func existingDataset(t testing.TB, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("codicefiscale", "testdata", "places.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return data
}

// assertUntouched requires the dataset to be byte for byte as before, with no
// temp file left next to it.
func assertUntouched(t testing.TB, path string, before []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(before) {
		t.Errorf("the previous dataset changed (err %v)", err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != filepath.Base(path) {
			t.Errorf("left behind: %s", e.Name())
		}
	}
}

func TestAFailingSourceLeavesThePreviousDatasetAndFailsTheCommand(t *testing.T) {
	path := freshDatasetPath(t)
	before := existingDataset(t, path)
	app := updateApp(t, path)
	// ANPR and ISTAT's report arrive; MAECI's table then fails for good.
	serveFixtures(t, httpclienttest.New(app).PreventStrayRequests().
		Respond("tabella_2_statiesteri.xlsx", httpclienttest.Status(404)), nil)

	app.Command("codice-fiscale:update-places").
		AssertFailed().
		AssertErrorOutputContains("tabella_2_statiesteri.xlsx")

	assertUntouched(t, path, before)
}

func TestASourceThatCannotBeParsedLeavesThePreviousDatasetAndFailsTheCommand(t *testing.T) {
	path := freshDatasetPath(t)
	before := existingDataset(t, path)
	app := updateApp(t, path)
	serveFixtures(t, httpclienttest.New(app).PreventStrayRequests().
		Respond("tabella_2_statiesteri.xlsx", httpclienttest.Text("this is not a spreadsheet")), nil)

	app.Command("codice-fiscale:update-places").
		AssertFailed().
		AssertErrorOutputContains("maeci_stati_esteri")

	assertUntouched(t, path, before)
}

func TestADroppedConnectionIsRetried(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path)
	var droppedPage2 atomic.Int32
	pages := istatPages(t, 0)
	http := httpclienttest.New(app).PreventStrayRequests().
		// ANPR drops twice and then answers.
		Respond("ANPR_archivio_comuni.csv", httpclienttest.NewSequence(
			httpclienttest.FailedConnection(),
			httpclienttest.FailedConnection(),
			httpclienttest.Text(string(fixture(t, "anpr_comuni_sample.csv"))),
		))
	// ISTAT's second page drops once.
	serveFixtures(t, http, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		if pageQuery(t, req, "PageNum") == 2 && droppedPage2.Add(1) == 1 {
			return httpclienttest.FailedConnection()
		}
		return pages
	}))

	app.Command("codice-fiscale:update-places").AssertSuccessful()

	if n := sentTo(http, "ANPR_archivio_comuni"); n != 3 {
		t.Errorf("ANPR was asked for %d times, want 3", n)
	}
	if n := sentTo(http, "Report/Spool"); n != 4 {
		t.Errorf("ISTAT was asked for %d times, want 4: three pages, one of them twice", n)
	}
}

func TestASourceThatKeepsDroppingFailsAfterThreeAttempts(t *testing.T) {
	path := freshDatasetPath(t)
	before := existingDataset(t, path)
	app := updateApp(t, path)
	http := serveFixtures(t, httpclienttest.New(app).PreventStrayRequests().
		Respond("tabella_2_statiesteri.xlsx", httpclienttest.FailedConnection()), nil)

	app.Command("codice-fiscale:update-places").AssertFailed()

	if n := sentTo(http, "tabella_2_statiesteri"); n != 3 {
		t.Errorf("asked %d times, want 3", n)
	}
	assertUntouched(t, path, before)
}

func TestAServerErrorIsRetriedButAClientErrorIsNot(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path)
	http := serveFixtures(t, httpclienttest.New(app).PreventStrayRequests().
		Respond("tabella_2_statiesteri.xlsx", httpclienttest.NewSequence(
			httpclienttest.Status(503),
			httpclienttest.Text(string(fixture(t, "tabella_2_statiesteri_sample.xlsx"))),
		)), nil)
	app.Command("codice-fiscale:update-places").AssertSuccessful()
	if n := sentTo(http, "tabella_2_statiesteri"); n != 2 {
		t.Errorf("asked %d times, want 2", n)
	}

	app = updateApp(t, freshDatasetPath(t))
	http = serveFixtures(t, httpclienttest.New(app).PreventStrayRequests().
		Respond("ANPR_archivio_comuni.csv", httpclienttest.Status(404)), nil)
	app.Command("codice-fiscale:update-places").AssertFailed()
	if n := sentTo(http, "ANPR_archivio_comuni"); n != 1 {
		t.Errorf("a 404 is final, but ANPR was asked for %d times", n)
	}
}

func TestAnIstatReportIsFetchedInFullPageByPage(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path)
	http := serveFixtures(t, httpclienttest.New(app).PreventStrayRequests(), nil)

	app.Command("codice-fiscale:update-places").AssertSuccessful()

	// 507 rows in pages of 200.
	var pages []int
	for _, req := range http.Sent() {
		if strings.Contains(req.URL, "Report/Spool") {
			if req.Method != "POST" || string(req.Body) != "{}" {
				t.Errorf("want a POST of {}, got %s %q", req.Method, req.Body)
			}
			pages = append(pages, pageQuery(t, req, "PageNum"))
		}
	}
	if len(pages) != 3 || pages[0] != 1 || pages[1] != 2 || pages[2] != 3 {
		t.Errorf("pages asked for: %v, want 1 2 3", pages)
	}
}

func TestAShortIstatReportIsDetectedRatherThanAccepted(t *testing.T) {
	path := freshDatasetPath(t)
	before := existingDataset(t, path)
	app := updateApp(t, path)
	// The report says 508 rows and delivers its 507.
	http := serveFixtures(t, httpclienttest.New(app).PreventStrayRequests(), istatPages(t, 1))

	app.Command("codice-fiscale:update-places").
		AssertFailed().
		AssertErrorOutputContains("collected 507 of 508 rows")

	if n := sentTo(http, "Report/Spool"); n != 3 {
		t.Errorf("%d pages fetched, want every declared page (3)", n)
	}
	assertUntouched(t, path, before)
}

const cutShortPage = `{"label":[],"totalRows":507,"bo`

func TestAnIstatPageCutShortIsRetried(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path)
	var cut atomic.Int32
	pages := istatPages(t, 0)
	http := serveFixtures(t, httpclienttest.New(app).PreventStrayRequests(),
		httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			// A 200 whose body stops in the middle of the JSON.
			if pageQuery(t, req, "PageNum") == 2 && cut.Add(1) == 1 {
				return httpclienttest.Text(cutShortPage)
			}
			return pages
		}))

	app.Command("codice-fiscale:update-places").
		AssertSuccessful().
		AssertOutputContains("563 domestic and 285 foreign")

	if n := sentTo(http, "Report/Spool"); n != 4 {
		t.Errorf("%d page requests, want 4", n)
	}
}

func TestAnIstatPageThatStaysCutShortFailsTheCommand(t *testing.T) {
	path := freshDatasetPath(t)
	before := existingDataset(t, path)
	app := updateApp(t, path)
	http := serveFixtures(t, httpclienttest.New(app).PreventStrayRequests(), httpclienttest.Text(cutShortPage))

	app.Command("codice-fiscale:update-places").
		AssertFailed().
		AssertErrorOutputContains("not a complete JSON page")

	if n := sentTo(http, "Report/Spool"); n != 3 {
		t.Errorf("%d requests, want 3 attempts at the first page", n)
	}
	assertUntouched(t, path, before)
}

func TestSourceURLsComeFromTheEnvironment(t *testing.T) {
	path := freshDatasetPath(t)
	app := updateApp(t, path, laraveltest.Env(map[string]string{
		"CODICEFISCALE_SOURCE_MUNICIPALITIES": "https://mirror.test/comuni.csv",
	}))
	http := httpclienttest.New(app).PreventStrayRequests().
		Respond("mirror.test/comuni.csv", httpclienttest.Text(string(fixture(t, "anpr_comuni_sample.csv"))))
	serveFixtures(t, http, nil)

	app.Command("codice-fiscale:update-places").AssertSuccessful()

	if sentTo(http, "mirror.test/comuni.csv") != 1 || sentTo(http, "ANPR_archivio_comuni") != 0 {
		t.Errorf("the ANPR source was not read from the configured URL: %v", http.Sent())
	}
}

func TestTheUpdateCommandCanBeScheduledByNameAndThePackageSchedulesNothingItself(t *testing.T) {
	// The README's snippet: an application that schedules the command by name
	// shows it in schedule:list.
	env := laraveltest.Env(map[string]string{"CODICEFISCALE_DATASET_PATH": freshDatasetPath(t)})
	scheduled := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelcf.New()},
		Schedule: func(_ context.Context, s *schedule.Schedule) {
			s.Command("codice-fiscale:update-places").Weekly()
		},
	}, env)
	scheduled.Command("schedule:list").AssertSuccessful().AssertOutputContains("codice-fiscale:update-places")

	// Without that line, the package schedules nothing.
	updateApp(t, freshDatasetPath(t)).Command("schedule:list").AssertOutputMissing("update-places")
}
