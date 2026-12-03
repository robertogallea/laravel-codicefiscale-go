package codicefiscale_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestDatasetRoundTripIsByteIdentical(t *testing.T) {
	path := testdataPath(t, "places.json")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := codicefiscale.LoadDataset(path)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "places.json")
	if err := ds.Save(out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("saved dataset differs from the Rust-built file (%d vs %d bytes)", len(got), len(want))
	}
	if !bytes.Equal(ds.MarshalDataset(), want) {
		t.Fatal("MarshalDataset differs from the Rust-built file")
	}
}

func TestDatasetHeader(t *testing.T) {
	h := loadFixtureDataset(t).Header()
	if h.PHPParityVersion != "3.3.0" {
		t.Errorf("PHPParityVersion = %q", h.PHPParityVersion)
	}
	want := mustDate(t, "2026-11-16")
	for _, k := range []string{"anpr_comuni", "istat_historical_countries", "istat_suppressed_comuni", "maeci_stati_esteri"} {
		if h.Sources[k] != want {
			t.Errorf("Sources[%s] = %v, want %v", k, h.Sources[k], want)
		}
	}
}

func TestDatasetWritesWithoutEscapingAndWithoutNewline(t *testing.T) {
	odd := "Valle <&>    \"q\" \\ \t \x01 à"
	date := codicefiscale.Date{Year: 1861, Month: time.March, Day: 17}
	p, err := codicefiscale.NewDomesticBirthPlace(mustCode(t, "A001"), odd, "TO", "", date, nil)
	if err != nil {
		t.Fatal(err)
	}
	ds := codicefiscale.NewDataset(codicefiscale.DatasetHeader{
		Sources:          map[string]codicefiscale.Date{"b": date, "a": date},
		PHPParityVersion: "3.3.0",
	}, []codicefiscale.BirthPlace{p})
	out := ds.MarshalDataset()
	want := `{"header":{"format_version":1,"sources":{"a":"1861-03-17","b":"1861-03-17"},"php_parity_version":"3.3.0"},` +
		"\"domestic\":[{\"code\":\"A001\",\"name\":\"Valle <&>    \\\"q\\\" \\\\ \\t \\u0001 à\"," +
		`"province":"TO","istat_code":"","valid_from":"1861-03-17","valid_to":null}],"foreign":[]}`
	if string(out) != want {
		t.Fatalf("got  %s\nwant %s", out, want)
	}
	back, err := codicefiscale.ParseDataset(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.MarshalDataset(), out) {
		t.Fatal("re-serialization differs")
	}
	for q := range back.Places() {
		if q.Name() != odd {
			t.Errorf("name = %q, want %q", q.Name(), odd)
		}
		if istat, ok := q.(codicefiscale.DomesticBirthPlace).ISTATCode(); !ok || istat != "" {
			t.Errorf("an empty ISTAT code must stay present, got %q, %v", istat, ok)
		}
	}
}

func TestParseDatasetRejectsUnknownFormatVersion(t *testing.T) {
	_, err := codicefiscale.ParseDataset([]byte(`{"header":{"format_version":2,"sources":{},"php_parity_version":"3.3.0"},"domestic":[],"foreign":[]}`))
	if !errors.Is(err, codicefiscale.ErrUnsupportedDatasetFormat) {
		t.Fatalf("error %v is not ErrUnsupportedDatasetFormat", err)
	}
	var ve *codicefiscale.UnsupportedDatasetFormatError
	if !errors.As(err, &ve) || ve.Found != 2 || ve.Supported != 1 {
		t.Fatalf("error %v: want Found 2, Supported 1", err)
	}
	if !strings.Contains(err.Error(), "2") || !strings.Contains(err.Error(), "1") {
		t.Errorf("message %q does not name both versions", err)
	}
}

func TestParseDatasetRejectsMalformedFiles(t *testing.T) {
	for name, in := range map[string]string{
		"not json":           `nope`,
		"no header":          `{"domestic":[],"foreign":[]}`,
		"no version":         `{"header":{"sources":{},"php_parity_version":"3"},"domestic":[],"foreign":[]}`,
		"bad code":           `{"header":{"format_version":1,"sources":{},"php_parity_version":"3"},"domestic":[{"code":"XX","name":"n","province":"p","istat_code":null,"valid_from":"1900-01-01","valid_to":null}],"foreign":[]}`,
		"bad date":           `{"header":{"format_version":1,"sources":{},"php_parity_version":"3"},"domestic":[{"code":"A001","name":"n","province":"p","istat_code":null,"valid_from":"1900-13-01","valid_to":null}],"foreign":[]}`,
		"foreign no country": `{"header":{"format_version":1,"sources":{},"php_parity_version":"3"},"domestic":[],"foreign":[{"code":"Z001","name":"n","country_code":"","valid_from":"1900-01-01","valid_to":null}]}`,
	} {
		if _, err := codicefiscale.ParseDataset([]byte(in)); err == nil {
			t.Errorf("%s: accepted", name)
		} else if errors.Is(err, codicefiscale.ErrUnsupportedDatasetFormat) {
			t.Errorf("%s: reported as a version problem: %v", name, err)
		}
	}
}

func TestSaveReplacesAtomicallyAndLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "places.json")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := loadFixtureDataset(t).Save(path); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("directory holds %d entries after save, want 1", len(entries))
	}
	if _, err := codicefiscale.LoadDataset(path); err != nil {
		t.Fatal(err)
	}
	// A failing save leaves the previous file untouched.
	bad := filepath.Join(dir, "missing", "places.json")
	if err := loadFixtureDataset(t).Save(bad); err == nil {
		t.Fatal("saving into a missing directory succeeded")
	}
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestForeignBirthPlaceAlwaysHasACountryCode(t *testing.T) {
	d := codicefiscale.Date{Year: 1900, Month: time.January, Day: 1}
	if _, err := codicefiscale.NewForeignBirthPlace(mustCode(t, "Z001"), "X", codicefiscale.CountryCode{}, d, nil); !errors.Is(err, codicefiscale.ErrInvalidCountryCode) {
		t.Fatalf("zero country accepted: %v", err)
	}
	n := 0
	for p := range loadFixtureDataset(t).Places() {
		if f, ok := p.(codicefiscale.ForeignBirthPlace); ok {
			n++
			if f.Country().String() == "" {
				t.Errorf("%s has no country code", f.Code())
			}
		}
	}
	if n == 0 {
		t.Fatal("no foreign birthplace in the dataset")
	}
}

func TestRetiredCodesResolve(t *testing.T) {
	repo := loadFixtureDataset(t).Repository()
	born := codicefiscale.Date{Year: 1950, Month: time.June, Day: 1}
	for code, name := range map[string]string{"Z135": "UNIONE SOVIETICA", "M215": "Balbido"} {
		c := mustCode(t, code)
		if !codicefiscale.IsAttributable(repo, c, born) {
			t.Errorf("%s is not attributable", code)
		}
		eras := repo.Eras(c)
		if len(eras) == 0 || !strings.EqualFold(eras[0].Name(), name) {
			t.Errorf("%s resolves to %v, want %s", code, eras, name)
		}
	}
}

func TestRepositoryIsSafeForConcurrentReads(t *testing.T) {
	repo := loadFixtureDataset(t).Repository()
	code := mustCode(t, "H501")
	date := codicefiscale.Date{Year: 1990, Month: time.January, Day: 1}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				repo.Eras(code)
				repo.Find(code, date)
				for range repo.Search("roma", codicefiscale.SearchOptions{}) {
				}
			}
		}()
	}
	wg.Wait()
}

func TestRepositoryCopiesAndOrdersEras(t *testing.T) {
	code := mustCode(t, "A001")
	mk := func(name string, from codicefiscale.Date) codicefiscale.BirthPlace {
		p, err := codicefiscale.NewDomesticBirthPlace(code, name, "TO", "001001", from, nil)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	places := []codicefiscale.BirthPlace{
		mk("NEW", codicefiscale.Date{Year: 1992, Month: 1, Day: 1}),
		mk("OLD", codicefiscale.Date{Year: 1861, Month: 3, Day: 17}),
	}
	repo := codicefiscale.NewInMemoryBirthPlaceRepository(places)
	places[0] = nil
	eras := repo.Eras(code)
	if len(eras) != 2 || eras[0].Name() != "OLD" || eras[1].Name() != "NEW" {
		t.Fatalf("eras = %v", eras)
	}
	if repo.Len() != 2 {
		t.Errorf("Len = %d", repo.Len())
	}
	if got := repo.Eras(mustCode(t, "B001")); len(got) != 0 {
		t.Errorf("unknown code has eras: %v", got)
	}
}
