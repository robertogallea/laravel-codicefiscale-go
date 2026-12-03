package codicefiscale_test

import (
	"errors"
	"testing"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestParseBirthPlaceCode(t *testing.T) {
	c, err := codicefiscale.ParseBirthPlaceCode(" h501\n")
	if err != nil || c.String() != "H501" || c.IsForeign() {
		t.Fatalf("got %v, %v", c, err)
	}
	z, _ := codicefiscale.ParseBirthPlaceCode("z135")
	if !z.IsForeign() {
		t.Error("Z135 is not foreign")
	}
	for _, bad := range []string{"", "H50", "H5011", "1501", "HH01", "H50à"} {
		if _, err := codicefiscale.ParseBirthPlaceCode(bad); !errors.Is(err, codicefiscale.ErrInvalidBirthPlaceCode) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestParseCountryCode(t *testing.T) {
	c, err := codicefiscale.ParseCountryCode(" sun ")
	if err != nil || c.String() != "SUN" {
		t.Fatalf("got %v, %v", c, err)
	}
	for _, bad := range []string{"", "SU", "SUNN", "S1N"} {
		if _, err := codicefiscale.ParseCountryCode(bad); !errors.Is(err, codicefiscale.ErrInvalidCountryCode) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestDate(t *testing.T) {
	d, err := codicefiscale.ParseDate("1861-03-17")
	if err != nil || d != (codicefiscale.Date{Year: 1861, Month: time.March, Day: 17}) {
		t.Fatalf("got %v, %v", d, err)
	}
	if d.String() != "1861-03-17" {
		t.Errorf("String = %q", d)
	}
	later := codicefiscale.Date{Year: 1861, Month: time.March, Day: 18}
	if d.Compare(later) >= 0 || later.Compare(d) <= 0 || d.Compare(d) != 0 || !d.Before(later) || !later.After(d) {
		t.Error("comparison is wrong")
	}
	for _, bad := range []string{"", "1861-3-17", "1861-02-30", "1861-13-01", "1861-03-17T00:00", "x"} {
		if _, err := codicefiscale.ParseDate(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, err := codicefiscale.ParseDate("2024-02-29"); err != nil {
		t.Errorf("leap day: %v", err)
	}
}

func TestNormalizePlaceName(t *testing.T) {
	for in, want := range map[string]string{
		"  Città   di Castello ": "CITTA DI CASTELLO",
		"L'Aquila":               "L'AQUILA",
		"calò":                   "CALO",
		"San Felice/St. Felix":   "SAN FELICEST FELIX",
		"Strauß":                 "STRAUSS",
	} {
		if got := codicefiscale.NormalizePlaceName(in); got != want {
			t.Errorf("NormalizePlaceName(%q) = %q, want %q", in, got, want)
		}
	}
}
