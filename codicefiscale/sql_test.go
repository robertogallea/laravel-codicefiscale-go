package codicefiscale_test

import (
	"testing"

	cf "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func TestScanAndValueOfCodiceFiscale(t *testing.T) {
	var c cf.CodiceFiscale
	if err := c.Scan(" rssmra80a01h501u"); err != nil {
		t.Fatal(err)
	}
	if v, err := c.Value(); err != nil || v != "RSSMRA80A01H501U" {
		t.Fatalf("Value() = %v, %v", v, err)
	}
	if err := c.Scan([]byte("RSSMRA80A01H501U")); err != nil {
		t.Fatalf("bytes: %v", err)
	}
}

func TestStrictScanFailsOnInvalidData(t *testing.T) {
	for _, src := range []any{nil, "garbage", "", 42, int64(7), true} {
		var c cf.CodiceFiscale
		if err := c.Scan(src); err == nil {
			t.Errorf("Scan(%#v) succeeded", src)
		}
	}
	if _, err := (cf.CodiceFiscale{}).Value(); err == nil {
		t.Error("the zero value was written")
	}
}

func TestLenientScanAndValue(t *testing.T) {
	for _, src := range []any{nil, "garbage", 42} {
		l := cf.Lenient{Valid: true}
		if err := l.Scan(src); err != nil || l.Valid {
			t.Errorf("Scan(%#v) = %v, Valid=%v", src, err, l.Valid)
		}
		if v, err := l.Value(); v != nil || err != nil {
			t.Errorf("not valid wrote %v, %v", v, err)
		}
	}
	var l cf.Lenient
	if err := l.Scan("rssmra80a01h501u"); err != nil || !l.Valid {
		t.Fatalf("%v %+v", err, l)
	}
	if v, _ := l.Value(); v != "RSSMRA80A01H501U" {
		t.Fatalf("Value() = %v", v)
	}
	// A not-valid Lenient writes NULL even if its value field is set.
	l.Valid = false
	if v, _ := l.Value(); v != nil {
		t.Fatalf("Value() = %v", v)
	}
}
