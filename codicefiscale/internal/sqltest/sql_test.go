package sqltest_test

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"

	cf "github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

func open(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // one in-memory database per connection
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE people (id INTEGER PRIMARY KEY, strict TEXT, lenient TEXT)`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRoundTripStoresPHPsNormalizedForm(t *testing.T) {
	db := open(t)
	c, err := cf.Parse("  rssmra80a01h501u ")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO people (id, strict, lenient) VALUES (1, ?, ?)`, c, cf.Lenient{CodiceFiscale: c, Valid: true}); err != nil {
		t.Fatal(err)
	}

	var raw, rawLenient string
	if err := db.QueryRow(`SELECT strict, lenient FROM people WHERE id = 1`).Scan(&raw, &rawLenient); err != nil {
		t.Fatal(err)
	}
	if raw != "RSSMRA80A01H501U" || rawLenient != raw {
		t.Fatalf("stored %q and %q, want the normalized form", raw, rawLenient)
	}

	var strict cf.CodiceFiscale
	var lenient cf.Lenient
	if err := db.QueryRow(`SELECT strict, lenient FROM people WHERE id = 1`).Scan(&strict, &lenient); err != nil {
		t.Fatal(err)
	}
	if strict != c || !lenient.Valid || lenient.CodiceFiscale != c {
		t.Fatalf("read back %v and %+v", strict, lenient)
	}
}

func TestNotValidLenientIsStoredAsNull(t *testing.T) {
	db := open(t)
	if _, err := db.Exec(`INSERT INTO people (id, strict, lenient) VALUES (1, 'RSSMRA80A01H501U', ?)`, cf.Lenient{}); err != nil {
		t.Fatal(err)
	}
	var isNull bool
	if err := db.QueryRow(`SELECT lenient IS NULL FROM people WHERE id = 1`).Scan(&isNull); err != nil || !isNull {
		t.Fatalf("lenient IS NULL = %v, %v", isNull, err)
	}
}

func TestCorruptRowFailsStrictAndReadsAsNotValidLenient(t *testing.T) {
	db := open(t)
	if _, err := db.Exec(`INSERT INTO people (id, strict, lenient) VALUES (1, 'legacy garbage', 'legacy garbage')`); err != nil {
		t.Fatal(err)
	}
	var strict cf.CodiceFiscale
	err := db.QueryRow(`SELECT strict FROM people WHERE id = 1`).Scan(&strict)
	if !errors.Is(err, cf.ErrInvalidCodiceFiscale) {
		t.Fatalf("strict scan: %v", err)
	}
	var lenient cf.Lenient
	if err := db.QueryRow(`SELECT lenient FROM people WHERE id = 1`).Scan(&lenient); err != nil || lenient.Valid {
		t.Fatalf("lenient scan: %+v, %v", lenient, err)
	}
}

func TestNullFailsStrictAndReadsAsNotValidLenient(t *testing.T) {
	db := open(t)
	if _, err := db.Exec(`INSERT INTO people (id) VALUES (1)`); err != nil {
		t.Fatal(err)
	}
	var strict cf.CodiceFiscale
	if err := db.QueryRow(`SELECT strict FROM people WHERE id = 1`).Scan(&strict); !errors.Is(err, cf.ErrNullCodiceFiscale) {
		t.Fatalf("strict scan of NULL: %v", err)
	}
	var viaPointer *cf.CodiceFiscale
	if err := db.QueryRow(`SELECT strict FROM people WHERE id = 1`).Scan(&viaPointer); err != nil || viaPointer != nil {
		t.Fatalf("pointer scan of NULL: %v, %v", viaPointer, err)
	}
	lenient := cf.Lenient{Valid: true}
	if err := db.QueryRow(`SELECT lenient FROM people WHERE id = 1`).Scan(&lenient); err != nil || lenient.Valid {
		t.Fatalf("lenient scan of NULL: %+v, %v", lenient, err)
	}
}

func TestZeroValueIsNeverWritten(t *testing.T) {
	db := open(t)
	if _, err := db.Exec(`INSERT INTO people (id, strict) VALUES (1, ?)`, cf.CodiceFiscale{}); err == nil {
		t.Fatal("the zero CodiceFiscale was written")
	}
}
