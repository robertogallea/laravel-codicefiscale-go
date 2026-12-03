package sources_test

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func inlineRow(r int, cells ...string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<row r="%d">`, r)
	for i, c := range cells {
		fmt.Fprintf(&sb, `<c r="%c%d" t="inlineStr"><is><t>%s</t></is></c>`, 'A'+i, r, c)
	}
	return sb.String() + `</row>`
}

func describe(p codicefiscale.BirthPlace) string {
	to := "open"
	if d, ok := p.ValidTo(); ok {
		to = d.String()
	}
	return p.Code().String() + "|" + p.Name() + "|" + p.ValidFrom().String() + "|" + to
}

// A synthetic world where every source contests some code, so the merge order
// is observable. The retired list holds B930, G380, H237 (domestic) and Z500
// (foreign, 1900-01-01 to open).
func TestBuildDatasetMergesBySourcePriority(t *testing.T) {
	anpr := "\xef\xbb\xbfID,DATAISTITUZIONE,DATACESSAZIONE,CODISTAT,CODCATASTALE,DENOMINAZIONE_IT,SIGLAPROVINCIA\n" +
		"1,1861-03-17,9999-12-31,058091,H501,Roma,RM\n" +
		"2,1861-03-17,9999-12-31,001002,A002,FromAnpr,TO\n" +
		"3,1861-03-17,9999-12-31,001003,G380,AnprPaugnano,TO\n"
	suppressed := `{"resultset":[
	 {"COD_CATASTO":"A002","COMUNE":"FromIstat","SIGLA_UTS":"TO","PRO_COM_T":"001002","DATA_INIZIO_AMMINISTRATIVA":"1923-01-01T00:00:00Z"},
	 {"COD_CATASTO":"B001","COMUNE":"SuppOnly","SIGLA_UTS":"TO","PRO_COM_T":"001004","DATA_INIZIO_AMMINISTRATIVA":"1923-01-01T00:00:00Z"},
	 {"COD_CATASTO":"B930","COMUNE":"SuppB930","SIGLA_UTS":"GO","PRO_COM_T":"001005","DATA_INIZIO_AMMINISTRATIVA":"1923-01-01T00:00:00Z"}]}`
	maeci := buildXLSX(t, maeciHeader+
		inlineRow(2, "MAECI500", "01/01/1900 00:00:00", "31/12/9999 00:00:00", "GBR", "Z500")+
		inlineRow(3, "Dated", "05/03/1950 00:00:00", "07/08/1960 00:00:00", "FRA", "Z999"), "", nil)
	countries := `{"resultset":[
	 {"COD_AT":"Z950","ISO_3166_ALPHA3":"DEU","DENOMINAZIONE_IT":"IstatOnly","TIPO_PAESE":"Stato"}]}`
	day := func(d int) codicefiscale.Date { return codicefiscale.Date{Year: 2026, Month: 11, Day: d} }
	ds, err := sources.BuildDataset(sources.SourceFiles{
		ANPRComuni:               sources.Download[[]byte]{Content: []byte(anpr), DownloadedOn: day(1)},
		ISTATSuppressedComuni:    sources.Download[[][]byte]{Content: [][]byte{[]byte(suppressed)}, DownloadedOn: day(2)},
		MAECIStatiEsteri:         sources.Download[[]byte]{Content: maeci, DownloadedOn: day(3)},
		ISTATHistoricalCountries: sources.Download[[]byte]{Content: []byte(countries), DownloadedOn: day(4)},
	})
	if err != nil {
		t.Fatal(err)
	}

	interesting := map[string]bool{"A002": true, "B001": true, "B930": true, "G380": true, "H501": true, "Z500": true, "Z950": true, "Z999": true, "H237": true}
	var got []string
	for p := range ds.Places() {
		if interesting[p.Code().String()] {
			got = append(got, describe(p))
		}
	}
	want := []string{
		"A002|FromAnpr|1861-03-17|open",
		"B001|SuppOnly|1861-03-17|1923-01-01",
		"B930|SuppB930|1861-03-17|1923-01-01",
		"G380|AnprPaugnano|1861-03-17|open",
		"H237|RUPINGRANDE|1861-03-17|open",
		"H501|Roma|1861-03-17|open",
		"Z500|MAECI500|1900-01-01|open",
		"Z950|IstatOnly|1900-01-01|open",
		"Z999|Dated|1950-03-05|1960-08-07",
	}
	if !slices.Equal(got, want) {
		t.Errorf("merged places:\n got %q\nwant %q", got, want)
	}

	wantSources := map[string]codicefiscale.Date{
		sources.ANPRComuni: day(1), sources.ISTATSuppressedComuni: day(2),
		sources.MAECIStatiEsteri: day(3), sources.ISTATHistoricalCountries: day(4),
	}
	if got := ds.Header().Sources; !maps.Equal(got, wantSources) {
		t.Errorf("header sources = %v, want %v", got, wantSources)
	}
}
