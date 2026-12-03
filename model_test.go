package laravelcf_test

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// Person is a model with one field of each kind: a strict codice fiscale, a
// nullable one and a lenient one. The core types are used as they are.
type Person struct {
	ID      int64
	Strict  codicefiscale.CodiceFiscale
	Maybe   *codicefiscale.CodiceFiscale
	Lenient codicefiscale.Lenient
}

func (Person) TableName() string { return "codice_fiscale_people" }

var peopleMigration = db.Migration{
	Name: "2026_12_03_120000_create_codice_fiscale_people_table",
	Run: func(ctx context.Context) error {
		return schema.Create(ctx, "codice_fiscale_people", func(table *schema.Blueprint) {
			table.ID()
			table.String("strict")
			table.String("maybe").Nullable()
			table.String("lenient").Nullable()
		})
	},
}

// modelApp boots an application on in-memory SQLite, whose database is fresh
// and rolled back for each test.
func modelApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	cfg := laraveltest.Config()
	cfg.Database.URL = "sqlite::memory:"
	return laraveltest.New(t, laravel.Options{
		Config:     cfg,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{peopleMigration},
	}, laraveltest.RefreshDatabase)
}

func mustParse(t *testing.T, s string) codicefiscale.CodiceFiscale {
	t.Helper()
	c, err := codicefiscale.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type storedRow struct {
	Strict  string  `db:"strict"`
	Maybe   *string `db:"maybe"`
	Lenient *string `db:"lenient"`
}

func rawRow(t *testing.T, ctx context.Context, id int64) storedRow {
	t.Helper()
	row, err := db.SelectOne[storedRow](ctx, "select strict, maybe, lenient from codice_fiscale_people where id = ?", id)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func TestModelFieldsRoundTripAndStoreTheNormalizedForm(t *testing.T) {
	ctx := modelApp(t).Context()
	c := mustParse(t, "  rssmra80a01h501u ")

	person := Person{
		Strict:  c,
		Maybe:   &c,
		Lenient: codicefiscale.Lenient{CodiceFiscale: c, Valid: true},
	}
	if err := model.Create(ctx, &person); err != nil {
		t.Fatal(err)
	}

	raw := rawRow(t, ctx, person.ID)
	if raw.Strict != "RSSMRA80A01H501U" || raw.Maybe == nil || *raw.Maybe != raw.Strict || raw.Lenient == nil || *raw.Lenient != raw.Strict {
		t.Fatalf("stored %+v, want the normalized form in every column", raw)
	}

	got, err := model.Find[Person](ctx, person.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Strict != c || got.Maybe == nil || *got.Maybe != c || !got.Lenient.Valid || got.Lenient.CodiceFiscale != c {
		t.Fatalf("loaded %+v", got)
	}
}

func TestModelNullableFieldsStoreAndReadNull(t *testing.T) {
	ctx := modelApp(t).Context()

	person := Person{Strict: mustParse(t, "RSSMRA80A01H501U")}
	if err := model.Create(ctx, &person); err != nil {
		t.Fatal(err)
	}

	raw := rawRow(t, ctx, person.ID)
	if raw.Maybe != nil || raw.Lenient != nil {
		t.Fatalf("stored %+v, want NULL for the pointer and the not-valid Lenient", raw)
	}
	got, err := model.Find[Person](ctx, person.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Maybe != nil || got.Lenient.Valid {
		t.Fatalf("loaded %+v, want nil and not valid", got)
	}
}

func TestModelRefusesToWriteTheZeroStrictValue(t *testing.T) {
	ctx := modelApp(t).Context()
	if err := model.Create(ctx, &Person{}); err == nil {
		t.Fatal("the zero CodiceFiscale was written")
	}
}

func TestCorruptStoredValueFailsToLoadStrictAndReadsAsNotValidLenient(t *testing.T) {
	ctx := modelApp(t).Context()
	if _, err := db.Exec(ctx, "insert into codice_fiscale_people (id, strict, maybe, lenient) values (1, 'RSSMRA80A01H501U', null, 'not a code')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into codice_fiscale_people (id, strict, maybe, lenient) values (2, 'corrupt', null, 'RSSMRA80A01H501U')"); err != nil {
		t.Fatal(err)
	}

	got, err := model.Find[Person](ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Lenient.Valid {
		t.Fatalf("a corrupt Lenient read as valid: %+v", got.Lenient)
	}

	if _, err := model.Find[Person](ctx, 2); err == nil {
		t.Fatal("a corrupt strict value loaded")
	}
}
