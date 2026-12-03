package codicefiscale_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// The domain corpus is exported from the PHP package and never edited by hand
// (ADR-0009). Its cases run against the repository loaded from
// testdata/places.json, the dataset the Rust port builds from the PHP
// fixtures; see testdata/README.md.

func testdataPath(t *testing.T, elem ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	return filepath.Join(append([]string{filepath.Dir(file), "testdata"}, elem...)...)
}

type domainCorpus struct {
	Header struct {
		FormatVersion int `json:"corpus_format_version"`
	} `json:"header"`
	Sections map[string]json.RawMessage `json:"sections"`
}

func loadDomainCorpus(t *testing.T) domainCorpus {
	t.Helper()
	data, err := os.ReadFile(testdataPath(t, "golden", "domain.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c domainCorpus
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if c.Header.FormatVersion != 1 {
		t.Fatalf("corpus_format_version = %d, want 1", c.Header.FormatVersion)
	}
	return c
}

func domainSection[T any](t *testing.T, name string) []T {
	t.Helper()
	raw, ok := loadDomainCorpus(t).Sections[name]
	if !ok {
		t.Fatalf("section %q is missing", name)
	}
	var cases []T
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatalf("section %q is empty", name)
	}
	return cases
}

func loadFixtureDataset(t *testing.T) *codicefiscale.Dataset {
	t.Helper()
	ds, err := codicefiscale.LoadDataset(testdataPath(t, "places.json"))
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

// corpusRecord is a birthplace as the corpus writes it. A missing ISTAT code
// is "" there; the core tells it apart from an empty one by a bool.
type corpusRecord struct {
	Kind        string  `json:"kind"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Province    *string `json:"province"`
	IstatCode   *string `json:"istat_code"`
	CountryCode *string `json:"country_code"`
	ValidFrom   string  `json:"valid_from"`
	ValidTo     *string `json:"valid_to"`
}

func recordOf(p codicefiscale.BirthPlace) corpusRecord {
	r := corpusRecord{Code: p.Code().String(), Name: p.Name(), ValidFrom: p.ValidFrom().String()}
	if to, ok := p.ValidTo(); ok {
		s := to.String()
		r.ValidTo = &s
	}
	switch p := p.(type) {
	case codicefiscale.DomesticBirthPlace:
		r.Kind = "domestic"
		prov := p.Province()
		r.Province = &prov
		istat, _ := p.ISTATCode()
		r.IstatCode = &istat
	case codicefiscale.ForeignBirthPlace:
		r.Kind = "foreign"
		c := p.Country().String()
		r.CountryCode = &c
	}
	return r
}

func recordsOf(places []codicefiscale.BirthPlace) []corpusRecord {
	out := make([]corpusRecord, len(places))
	for i, p := range places {
		out[i] = recordOf(p)
	}
	return out
}

func mustCode(t *testing.T, s string) codicefiscale.BirthPlaceCode {
	t.Helper()
	c, err := codicefiscale.ParseBirthPlaceCode(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func mustDate(t *testing.T, s string) codicefiscale.Date {
	t.Helper()
	d, err := codicefiscale.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestGoldenDataset(t *testing.T) {
	cases := domainSection[corpusRecord](t, "dataset")
	if len(cases) != 848 {
		t.Fatalf("corpus has %d dataset records, want 848", len(cases))
	}
	ds := loadFixtureDataset(t)
	var got []corpusRecord
	for p := range ds.Places() {
		got = append(got, recordOf(p))
	}
	if len(got) != len(cases) {
		t.Fatalf("dataset has %d records, corpus %d", len(got), len(cases))
	}
	for i := range cases {
		if !reflect.DeepEqual(got[i], cases[i]) {
			t.Errorf("record %d = %+v, want %+v", i, got[i], cases[i])
		}
	}
}

func TestGoldenDatasetErasResolvePerCode(t *testing.T) {
	cases := domainSection[corpusRecord](t, "dataset")
	repo := loadFixtureDataset(t).Repository()
	want := map[string]int{}
	for _, c := range cases {
		want[c.Code]++
	}
	for code, n := range want {
		if got := len(repo.Eras(mustCode(t, code))); got != n {
			t.Errorf("Eras(%s) has %d eras, want %d", code, got, n)
		}
	}
}

func TestGoldenBirthplaces(t *testing.T) {
	type tc struct {
		Code             string         `json:"code"`
		BirthDate        string         `json:"birth_date"`
		Eras             []corpusRecord `json:"eras"`
		Attributable     bool           `json:"attributable"`
		AttributableEra  *corpusRecord  `json:"attributable_era"`
		ValidOnBirthDate *corpusRecord  `json:"valid_on_birth_date"`
	}
	repo := loadFixtureDataset(t).Repository()
	opt := func(p codicefiscale.BirthPlace, ok bool) *corpusRecord {
		if !ok {
			return nil
		}
		r := recordOf(p)
		return &r
	}
	for _, c := range domainSection[tc](t, "birthplaces") {
		code, date := mustCode(t, c.Code), mustDate(t, c.BirthDate)
		label := c.Code + " born " + c.BirthDate
		if got := recordsOf(repo.Eras(code)); !reflect.DeepEqual(got, c.Eras) && (len(got) != 0 || len(c.Eras) != 0) {
			t.Errorf("eras, %s: %+v, want %+v", label, got, c.Eras)
		}
		if got := codicefiscale.IsAttributable(repo, code, date); got != c.Attributable {
			t.Errorf("attributable, %s: %v, want %v", label, got, c.Attributable)
		}
		if got := opt(codicefiscale.AttributableEra(repo, code, date)); !reflect.DeepEqual(got, c.AttributableEra) {
			t.Errorf("attributable era, %s: %+v, want %+v", label, got, c.AttributableEra)
		}
		if got := opt(repo.Find(code, date)); !reflect.DeepEqual(got, c.ValidOnBirthDate) {
			t.Errorf("valid on birth date, %s: %+v, want %+v", label, got, c.ValidOnBirthDate)
		}
	}
}

func TestGoldenNameSearch(t *testing.T) {
	type tc struct {
		Query   string         `json:"query"`
		On      *string        `json:"on"`
		Limit   *int           `json:"limit"`
		Results []corpusRecord `json:"results"`
	}
	repo := loadFixtureDataset(t).Repository()
	for _, c := range domainSection[tc](t, "name_search") {
		opts := codicefiscale.SearchOptions{Limit: c.Limit}
		if c.On != nil {
			d := mustDate(t, *c.On)
			opts.On = &d
		}
		got := []corpusRecord{}
		for p := range repo.Search(c.Query, opts) {
			got = append(got, recordOf(p))
		}
		want := c.Results
		if want == nil {
			want = []corpusRecord{}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("search %q on %v limit %v: %+v, want %+v", c.Query, c.On, c.Limit, got, want)
		}
	}
}

// Guards against the corpus growing a section no harness runs. The sections
// listed as pending belong to later tickets.
func TestEveryDomainGoldenSectionIsAccountedFor(t *testing.T) {
	run := []string{"dataset", "birthplaces", "name_search"}
	pending := []string{"parsing", "validation", "generation", "matching"}
	for name := range loadDomainCorpus(t).Sections {
		if !slices.Contains(run, name) && !slices.Contains(pending, name) {
			t.Errorf("section %q has no test", name)
		}
	}
}
