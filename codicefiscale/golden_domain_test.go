package codicefiscale_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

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

// parserOptionsFor are the options a parsing or validation case ran with: the
// default resolver at the case's reference date and maximum age.
func parserOptionsFor(t *testing.T, referenceDate string, maxAge int) []codicefiscale.Option {
	t.Helper()
	return []codicefiscale.Option{
		codicefiscale.WithReferenceDate(mustDate(t, referenceDate)),
		codicefiscale.WithMaxAge(maxAge),
	}
}

func TestGoldenParsing(t *testing.T) {
	type tc struct {
		Input              string        `json:"input"`
		ReferenceDate      string        `json:"reference_date"`
		MaxAge             int           `json:"max_age"`
		SurnameCode        string        `json:"surname_code"`
		NameCode           string        `json:"name_code"`
		Gender             string        `json:"gender"`
		BirthMonth         int           `json:"birth_month"`
		BirthDay           int           `json:"birth_day"`
		BirthPlaceCode     string        `json:"birth_place_code"`
		IsOmocodia         bool          `json:"is_omocodia"`
		PossibleBirthYears [2]int        `json:"possible_birth_years"`
		BirthDate          *string       `json:"birth_date"`
		BirthYear          *int          `json:"birth_year"`
		BirthPlace         *corpusRecord `json:"birth_place"`
	}
	repo := loadFixtureDataset(t).Repository()
	cases := domainSection[tc](t, "parsing")
	if len(cases) != 78 {
		t.Fatalf("corpus has %d parsing cases, want 78", len(cases))
	}
	for _, c := range cases {
		label := c.Input + " (reference date " + c.ReferenceDate + ")"
		cf, err := codicefiscale.Parse(c.Input)
		if err != nil {
			t.Errorf("%s: %v", label, err)
			continue
		}
		parser, err := codicefiscale.NewParser(repo, parserOptionsFor(t, c.ReferenceDate, c.MaxAge)...)
		if err != nil {
			t.Fatal(err)
		}
		p := parser.Parse(cf)
		check := func(what string, got, want any) {
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s, %s: %v, want %v", what, label, got, want)
			}
		}
		check("surname code", p.SurnameCode(), c.SurnameCode)
		check("name code", p.NameCode(), c.NameCode)
		check("gender", p.Gender().String(), c.Gender)
		check("month", int(p.BirthMonth()), c.BirthMonth)
		check("day", p.BirthDay(), c.BirthDay)
		check("birthplace code", p.BirthPlaceCode().String(), c.BirthPlaceCode)
		check("omocodia", p.IsOmocodia(), c.IsOmocodia)
		check("possible years", p.PossibleBirthYears(), c.PossibleBirthYears)
		var date *string
		if d, ok := p.BirthDate(); ok {
			s := d.String()
			date = &s
		}
		check("birth date", date, c.BirthDate)
		var year *int
		if y, ok := p.BirthYear(); ok {
			year = &y
		}
		check("birth year", year, c.BirthYear)
		var place *corpusRecord
		if bp, ok := p.BirthPlace(); ok {
			r := recordOf(bp)
			place = &r
		}
		check("birthplace", place, c.BirthPlace)
	}
}

func TestGoldenValidation(t *testing.T) {
	type tc struct {
		Input         string   `json:"input"`
		ReferenceDate string   `json:"reference_date"`
		MaxAge        int      `json:"max_age"`
		Valid         bool     `json:"valid"`
		Errors        []string `json:"errors"`
	}
	var header struct {
		Names []string `json:"validation_error_names"`
	}
	raw, err := os.ReadFile(testdataPath(t, "golden", "domain.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Header json.RawMessage `json:"header"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(doc.Header, &header); err != nil {
		t.Fatal(err)
	}
	wantNames := []string{
		string(codicefiscale.InvalidFormat), string(codicefiscale.InvalidChecksum), string(codicefiscale.InvalidDate),
		string(codicefiscale.UnknownBirthPlace), string(codicefiscale.BirthPlaceNotAttributable),
	}
	if !slices.Equal(header.Names, wantNames) {
		t.Errorf("error names = %v, corpus has %v", wantNames, header.Names)
	}

	repo := loadFixtureDataset(t).Repository()
	cases := domainSection[tc](t, "validation")
	if len(cases) != 42 {
		t.Fatalf("corpus has %d validation cases, want 42", len(cases))
	}
	for _, c := range cases {
		label := c.Input + " (reference date " + c.ReferenceDate + ")"
		v, err := codicefiscale.NewValidator(repo, parserOptionsFor(t, c.ReferenceDate, c.MaxAge)...)
		if err != nil {
			t.Fatal(err)
		}
		res := v.Validate(c.Input)
		got := []string{}
		for _, e := range res.Errors() {
			got = append(got, string(e))
		}
		if !slices.Equal(got, c.Errors) {
			t.Errorf("errors, %s: %v, want %v", label, got, c.Errors)
		}
		if res.IsValid() != c.Valid {
			t.Errorf("valid, %s: %v, want %v", label, res.IsValid(), c.Valid)
		}
	}
}

// corpusDate reads a date as the corpus writes it. PHP's DateTimeImmutable
// lets a day overflow its month (1995-04-31 is 1995-05-01); a Date cannot, so
// that overflow is reproduced here, before the date reaches the API.
func corpusDate(t *testing.T, s string) codicefiscale.Date {
	t.Helper()
	if d, err := codicefiscale.ParseDate(s); err == nil {
		return d
	}
	var y, m, d int
	if _, err := fmt.Sscanf(s, "%d-%d-%d", &y, &m, &d); err != nil {
		t.Fatal(err)
	}
	n := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	return codicefiscale.Date{Year: n.Year(), Month: n.Month(), Day: n.Day()}
}

func corpusGender(t *testing.T, s string) codicefiscale.Gender {
	t.Helper()
	switch s {
	case "M":
		return codicefiscale.Male
	case "F":
		return codicefiscale.Female
	}
	t.Fatalf("unknown gender %q", s)
	return 0
}

// errorIdentifiers maps the corpus header's error_identifiers to the Go error
// that stands for each (ADR-0009). A new identifier fails the test until it
// is mapped.
var errorIdentifiers = map[string]error{
	"InvalidBirthPlaceCodeException": codicefiscale.ErrInvalidBirthPlaceCode,
}

func TestGoldenErrorIdentifiersAreAllMapped(t *testing.T) {
	raw, err := os.ReadFile(testdataPath(t, "golden", "domain.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Header struct {
			ErrorIdentifiers map[string]string `json:"error_identifiers"`
		} `json:"header"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Header.ErrorIdentifiers) != len(errorIdentifiers) {
		t.Fatalf("corpus has %d error identifiers, the harness maps %d", len(doc.Header.ErrorIdentifiers), len(errorIdentifiers))
	}
	for id := range doc.Header.ErrorIdentifiers {
		if errorIdentifiers[id] == nil {
			t.Errorf("error identifier %q is not mapped", id)
		}
	}
}

func TestGoldenGeneration(t *testing.T) {
	type tc struct {
		FirstName  string  `json:"first_name"`
		LastName   string  `json:"last_name"`
		BirthDate  string  `json:"birth_date"`
		BirthPlace string  `json:"birth_place"`
		Gender     string  `json:"gender"`
		Code       *string `json:"code"`
		Error      *string `json:"error"`
	}
	cases := domainSection[tc](t, "generation")
	if len(cases) != 59 {
		t.Fatalf("corpus has %d generation cases, want 59", len(cases))
	}
	g := codicefiscale.NewGenerator(loadFixtureDataset(t).Repository())
	generated, rejected := 0, 0
	for _, c := range cases {
		label := fmt.Sprintf("%q %q born %s at %q", c.FirstName, c.LastName, c.BirthDate, c.BirthPlace)
		got, err := g.GenerateFromParts(c.FirstName, c.LastName, corpusDate(t, c.BirthDate), corpusGender(t, c.Gender), c.BirthPlace)
		switch {
		case c.Code != nil && c.Error == nil:
			if err != nil {
				t.Errorf("%s: %v", label, err)
			} else if got.String() != *c.Code {
				t.Errorf("%s: %s, want %s", label, got, *c.Code)
			}
			generated++
		case c.Code == nil && c.Error != nil:
			want, ok := errorIdentifiers[*c.Error]
			if !ok {
				t.Errorf("%s: unmapped error identifier %q", label, *c.Error)
				continue
			}
			var genErr *codicefiscale.GenerationError
			var codeErr *codicefiscale.CodeError
			if !errors.Is(err, want) || !errors.As(err, &genErr) || !errors.As(err, &codeErr) {
				t.Errorf("%s: error %v does not match %v, *GenerationError and *CodeError", label, err, want)
			}
			rejected++
		default:
			t.Fatalf("%s: unexpected corpus case", label)
		}
	}
	if generated != 53 || rejected != 6 {
		t.Errorf("generated %d and rejected %d, want 53 and 6", generated, rejected)
	}
}

func TestGoldenMatching(t *testing.T) {
	type person struct {
		FirstName  *string `json:"first_name"`
		LastName   *string `json:"last_name"`
		BirthDate  *string `json:"birth_date"`
		BirthPlace *string `json:"birth_place"`
		Gender     *string `json:"gender"`
	}
	type tc struct {
		Input         string   `json:"input"`
		ReferenceDate string   `json:"reference_date"`
		Person        person   `json:"person"`
		Matches       bool     `json:"matches"`
		Matched       []string `json:"matched"`
		Mismatched    []string `json:"mismatched"`
		Skipped       []string `json:"skipped"`
	}
	repo := loadFixtureDataset(t).Repository()
	cases := domainSection[tc](t, "matching")
	if len(cases) != 36 {
		t.Fatalf("corpus has %d matching cases, want 36", len(cases))
	}
	names := func(fields []codicefiscale.PersonField) []string {
		out := []string{}
		for _, f := range fields {
			out = append(out, string(f))
		}
		return out
	}
	for _, c := range cases {
		label := fmt.Sprintf("%s %+v", c.Input, c.Person)
		cf, err := codicefiscale.Parse(c.Input)
		if err != nil {
			t.Fatal(err)
		}
		var p codicefiscale.PartialPerson
		if v := c.Person.FirstName; v != nil {
			p = p.WithFirstName(*v)
		}
		if v := c.Person.LastName; v != nil {
			p = p.WithLastName(*v)
		}
		if v := c.Person.BirthDate; v != nil {
			p = p.WithBirthDate(corpusDate(t, *v))
		}
		if v := c.Person.BirthPlace; v != nil {
			p = p.WithBirthPlaceCode(mustCode(t, *v))
		}
		if v := c.Person.Gender; v != nil {
			p = p.WithGender(corpusGender(t, *v))
		}
		m, err := codicefiscale.NewMatcher(repo, codicefiscale.WithReferenceDate(mustDate(t, c.ReferenceDate)))
		if err != nil {
			t.Fatal(err)
		}
		res := m.Match(cf, p)
		for what, pair := range map[string][2][]string{
			"matched":    {names(res.Matched()), c.Matched},
			"mismatched": {names(res.Mismatched()), c.Mismatched},
			"skipped":    {names(res.Skipped()), c.Skipped},
		} {
			if !slices.Equal(pair[0], pair[1]) {
				t.Errorf("%s, %s: %v, want %v", what, label, pair[0], pair[1])
			}
		}
		if res.Matches() != c.Matches {
			t.Errorf("matches, %s: %v, want %v", label, res.Matches(), c.Matches)
		}
	}
}

// Guards against the corpus growing a section no harness runs.
func TestEveryDomainGoldenSectionIsAccountedFor(t *testing.T) {
	run := []string{"dataset", "birthplaces", "name_search", "parsing", "validation", "generation", "matching"}
	for name := range loadDomainCorpus(t).Sections {
		if !slices.Contains(run, name) {
			t.Errorf("section %q has no test", name)
		}
	}
	for _, name := range run {
		if _, ok := loadDomainCorpus(t).Sections[name]; !ok {
			t.Errorf("section %q is run but absent from the corpus", name)
		}
	}
}
