package codicefiscale_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// The corpus is exported from the PHP package and never edited by hand
// (ADR-0009); see testdata/README.md.

type structuralCorpus struct {
	Header struct {
		FormatVersion int `json:"corpus_format_version"`
	} `json:"header"`
	Sections map[string]json.RawMessage `json:"sections"`
}

func loadCorpus(t *testing.T) structuralCorpus {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "testdata", "golden", "structural.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c structuralCorpus
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if c.Header.FormatVersion != 1 {
		t.Fatalf("corpus_format_version = %d, want 1", c.Header.FormatVersion)
	}
	return c
}

func section[T any](t *testing.T, name string) []T {
	t.Helper()
	raw, ok := loadCorpus(t).Sections[name]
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

func TestGoldenFormat(t *testing.T) {
	type tc struct {
		Input   string  `json:"input"`
		TryFrom *string `json:"try_from"`
		Error   *string `json:"error"`
	}
	for _, c := range section[tc](t, "format") {
		cf, err := codicefiscale.Parse(c.Input)
		if c.TryFrom == nil {
			if c.Error == nil {
				t.Fatalf("corpus case %q has neither value nor error", c.Input)
			}
			if err == nil {
				t.Errorf("Parse(%q) = %v, want error", c.Input, cf)
				continue
			}
			if !errors.Is(err, codicefiscale.ErrInvalidCodiceFiscale) {
				t.Errorf("Parse(%q) error %v is not ErrInvalidCodiceFiscale", c.Input, err)
			}
			var pe *codicefiscale.ParseError
			if !errors.As(err, &pe) {
				t.Errorf("Parse(%q) error %v is not a *ParseError", c.Input, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q): %v", c.Input, err)
			continue
		}
		if cf.String() != *c.TryFrom {
			t.Errorf("Parse(%q) = %q, want %q", c.Input, cf, *c.TryFrom)
		}
	}
}

func TestGoldenChecksumCalculate(t *testing.T) {
	type tc struct {
		Input          string `json:"input"`
		CheckCharacter string `json:"check_character"`
	}
	for _, c := range section[tc](t, "checksum_calculate") {
		got, err := codicefiscale.CheckCharacter(c.Input)
		if err != nil {
			t.Errorf("CheckCharacter(%q): %v", c.Input, err)
			continue
		}
		if string(got) != c.CheckCharacter {
			t.Errorf("CheckCharacter(%q) = %q, want %q", c.Input, got, c.CheckCharacter)
		}
	}
}

func TestGoldenChecksumVerify(t *testing.T) {
	type tc struct {
		Code  string `json:"code"`
		Valid bool   `json:"valid"`
	}
	for _, c := range section[tc](t, "checksum_verify") {
		if got := codicefiscale.VerifyCheckCharacter(c.Code); got != c.Valid {
			t.Errorf("VerifyCheckCharacter(%q) = %v, want %v", c.Code, got, c.Valid)
		}
		cf, err := codicefiscale.Parse(c.Code)
		if err != nil {
			t.Errorf("Parse(%q): %v", c.Code, err)
			continue
		}
		if got := cf.HasValidCheckCharacter(); got != c.Valid {
			t.Errorf("%q.HasValidCheckCharacter() = %v, want %v", c.Code, got, c.Valid)
		}
	}
}

func TestGoldenOmocodiaCanonical(t *testing.T) {
	type tc struct {
		Input     string `json:"input"`
		Canonical string `json:"canonical"`
		Level     int    `json:"level"`
	}
	for _, c := range section[tc](t, "omocodia_canonical") {
		cf, err := codicefiscale.Parse(c.Input)
		if err != nil {
			t.Errorf("Parse(%q): %v", c.Input, err)
			continue
		}
		if got := cf.Canonical().String(); got != c.Canonical {
			t.Errorf("%q.Canonical() = %q, want %q", c.Input, got, c.Canonical)
		}
		if got := cf.OmocodiaLevel(); got != c.Level {
			t.Errorf("%q.OmocodiaLevel() = %d, want %d", c.Input, got, c.Level)
		}
	}
}

func TestGoldenOmocodiaEquivalence(t *testing.T) {
	type tc struct {
		A          string `json:"a"`
		B          string `json:"b"`
		Equivalent bool   `json:"equivalent"`
	}
	for _, c := range section[tc](t, "omocodia_equivalence") {
		a, err := codicefiscale.Parse(c.A)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.A, err)
		}
		b, err := codicefiscale.Parse(c.B)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.B, err)
		}
		if got := a.IsEquivalentTo(b); got != c.Equivalent {
			t.Errorf("%s.IsEquivalentTo(%s) = %v, want %v", a, b, got, c.Equivalent)
		}
	}
}

// The corpus indexes variants in the order PHP yields them: bit 6 of the
// index selects the first eligible position, bit 0 the last. OmocodiaPositions
// keys its set the other way round (bit i is the i-th eligible position), so
// the index is bit-reversed.
func positionsForIndex(index int) codicefiscale.OmocodiaPositions {
	var bits uint8
	for i := range 7 {
		if index&(1<<i) != 0 {
			bits |= 1 << (6 - i)
		}
	}
	p, ok := codicefiscale.OmocodiaPositionsFromBits(bits)
	if !ok {
		panic("7-bit mask rejected")
	}
	return p
}

func TestGoldenOmocodiaVariants(t *testing.T) {
	type variant struct {
		Index int    `json:"index"`
		Code  string `json:"code"`
		Level int    `json:"level"`
	}
	type tc struct {
		Input    string    `json:"input"`
		Scope    string    `json:"scope"`
		Variants []variant `json:"variants"`
	}
	for _, c := range section[tc](t, "omocodia_variants") {
		cf, err := codicefiscale.Parse(c.Input)
		if err != nil {
			t.Errorf("Parse(%q): %v", c.Input, err)
			continue
		}
		for _, v := range c.Variants {
			pos := positionsForIndex(v.Index)
			got := cf.OmocodiaVariant(pos)
			if got.String() != v.Code {
				t.Errorf("%q variant %d = %q, want %q", c.Input, v.Index, got, v.Code)
			}
			if got.OmocodiaLevel() != v.Level {
				t.Errorf("%q variant %d level = %d, want %d", c.Input, v.Index, got.OmocodiaLevel(), v.Level)
			}
			if got.OmocodiaPositions() != pos {
				t.Errorf("%q variant %d positions = %v, want %v", c.Input, v.Index, got.OmocodiaPositions(), pos)
			}
		}
		if c.Scope == "full" {
			var codes []string
			for v := range cf.OmocodiaVariants() {
				codes = append(codes, v.String())
			}
			want := make([]string, len(c.Variants))
			for i, v := range c.Variants {
				want[i] = v.Code
			}
			if !slices.Equal(codes, want) {
				t.Errorf("%q OmocodiaVariants() differs from the corpus", c.Input)
			}
		}
	}
}

// Guards against the corpus growing a section this harness silently ignores.
func TestEveryGoldenSectionIsRun(t *testing.T) {
	run := []string{"format", "checksum_calculate", "checksum_verify",
		"omocodia_canonical", "omocodia_equivalence", "omocodia_variants"}
	for name := range loadCorpus(t).Sections {
		if !slices.Contains(run, name) {
			t.Errorf("section %q has no test", name)
		}
	}
}
