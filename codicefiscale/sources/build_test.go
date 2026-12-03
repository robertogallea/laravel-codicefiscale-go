package sources_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/sources"
)

const fixtures = "../testdata/golden/fixtures"

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtures, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func fixtureFiles(t *testing.T) sources.SourceFiles {
	t.Helper()
	day := codicefiscale.Date{Year: 2026, Month: 11, Day: 16}
	return sources.SourceFiles{
		ANPRComuni:               sources.Download[[]byte]{Content: fixture(t, "anpr_comuni_sample.csv"), DownloadedOn: day},
		ISTATSuppressedComuni:    sources.Download[[][]byte]{Content: [][]byte{fixture(t, "istat_comuni_soppressi_sample.json")}, DownloadedOn: day},
		MAECIStatiEsteri:         sources.Download[[]byte]{Content: fixture(t, "tabella_2_statiesteri_sample.xlsx"), DownloadedOn: day},
		ISTATHistoricalCountries: sources.Download[[]byte]{Content: fixture(t, "istat_storico_paesi_esteri_sample.json"), DownloadedOn: day},
	}
}

func TestBuildDatasetReproducesTheRustBuiltDataset(t *testing.T) {
	ds, err := sources.BuildDataset(fixtureFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../testdata/places.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := ds.MarshalDataset(); !bytes.Equal(got, want) {
		t.Fatalf("built dataset differs from testdata/places.json (%d bytes, want %d)", len(got), len(want))
	}
}

func TestBuildDatasetFailsOnAnUnusableSource(t *testing.T) {
	files := fixtureFiles(t)
	files.ISTATHistoricalCountries.Content = []byte(`{"nope":[]}`)
	_, err := sources.BuildDataset(files)
	var se *sources.SourceError
	if !asSourceError(err, &se) || se.Source != sources.ISTATHistoricalCountries {
		t.Fatalf("err = %v, want a SourceError for %s", err, sources.ISTATHistoricalCountries)
	}
}
