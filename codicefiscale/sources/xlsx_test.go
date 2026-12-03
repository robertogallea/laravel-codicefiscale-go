package sources_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/sources"
)

const maeciHeader = `<row r="1"><c r="A1" t="inlineStr"><is><t>DENOMINAZIONE</t></is></c><c r="B1" t="inlineStr"><is><t>DATAINIZIOVALIDITA</t></is></c><c r="C1" t="inlineStr"><is><t>DATAFINEVALIDITA</t></is></c><c r="D1" t="inlineStr"><is><t>CODISO3166_1_ALPHA3</t></is></c><c r="E1" t="inlineStr"><is><t>CODAT</t></is></c></row>`

// buildXLSX writes a minimal workbook whose first sheet is sheetXML's
// worksheet; extra holds additional zip entries.
func buildXLSX(t *testing.T, sheetXML, sharedXML string, extra map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(content))
	}
	add("xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="First" sheetId="7" r:id="rId9"/><sheet name="Second" sheetId="8" r:id="rId1"/></sheets></workbook>`)
	add("xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="x/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId9" Type="x/worksheet" Target="worksheets/data.xml"/><Relationship Id="rId5" Type="http://x/sharedStrings" Target="strings.xml"/></Relationships>`)
	add("xl/worksheets/data.xml", `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`+sheetXML+`</sheetData></worksheet>`)
	add("xl/worksheets/sheet1.xml", `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="b"><v>1</v></c></sheetData></worksheet>`)
	if sharedXML != "" {
		add("xl/strings.xml", `<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`+sharedXML+`</sst>`)
	}
	for n, c := range extra {
		add(n, c)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func parseMAECI(t *testing.T, rows, shared string) ([]string, error) {
	t.Helper()
	places, err := sources.ParseMAECIStatiEsteri(buildXLSX(t, maeciHeader+rows, shared, nil))
	var out []string
	for _, p := range places {
		out = append(out, p.Code().String()+"|"+p.Name())
	}
	return out, err
}

func TestXLSXReadsEveryCellTypeFromTheFirstSheetInTheWorkbook(t *testing.T) {
	shared := `<si><t>FRANCIA</t></si><si><r><t>GER</t></r><r><rPr/><t>MANIA</t></r><rPh><t>ignored</t></rPh></si><si><t>FRA</t></si>`
	rows := `<row r="2">` +
		`<c r="A2" t="s"><v>0</v></c>` + // shared string
		`<c r="B2" t="str"><f>CONCAT("01/01/",1900)</f><v>01/01/1900 00:00:00</v></c>` + // formula string
		`<c r="C2" t="str"><v>31/12/9999 00:00:00</v></c>` +
		`<c r="D2" t="s"><v>2</v></c>` +
		`<c r="E2" t="inlineStr"><is><t>Z110</t></is></c></row>` +
		// a gap: column A missing (name empty), rich text name in a shared string
		`<row r="3"><c r="B3" t="inlineStr"><is><r><t>01/01/1900</t></r></is></c><c r="C3" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D3" t="s"><v>2</v></c><c r="E3" t="s"><v>1</v></c></row>` +
		// a numeric CODAT: not a code, skipped
		`<row r="4"><c r="A4" t="inlineStr"><is><t>NUM</t></is></c><c r="E4"><v>42</v></c><c r="D4" t="s"><v>2</v></c></row>`
	got, err := parseMAECI(t, rows, shared)
	if err != nil {
		t.Fatal(err)
	}
	// Row 3's CODAT is "GERMANIA" (not a code), so only row 2 is kept.
	if len(got) != 1 || got[0] != "Z110|FRANCIA" {
		t.Fatalf("got %v", got)
	}
}

func TestXLSXRichTextSharedStringAndGapsLandInTheRightColumn(t *testing.T) {
	shared := `<si><r><t>Z1</t></r><r><t>10</t></r></si><si><t>ITA</t></si>`
	// The name column (A) is missing: the name reads as empty, the rest stays aligned.
	rows := `<row r="2"><c r="B2" t="inlineStr"><is><t>01/01/1900</t></is></c><c r="C2" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D2" t="s"><v>1</v></c><c r="E2" t="s"><v>0</v></c></row>`
	got, err := parseMAECI(t, rows, shared)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "Z110|" {
		t.Fatalf("got %v", got)
	}
}

func TestXLSXNumbersReadAsTheTextCalamineGives(t *testing.T) {
	// A numeric CODAT can't be a code, but a numeric name shows the conversion:
	// 1.0 reads "1", 0.5 reads "0.5", 1e21 reads in full with no exponent.
	for _, tc := range []struct{ v, want string }{
		{"1", "1"}, {"1.0", "1"}, {"0.5", "0.5"}, {"43466", "43466"}, {"1E21", "1000000000000000000000"}, {"1.5e-7", "0.00000015"},
	} {
		rows := `<row r="2"><c r="A2"><v>` + tc.v + `</v></c><c r="B2" t="n"><v>x</v></c></row>`
		_, err := parseMAECI(t, rows, "")
		if err == nil {
			t.Fatalf("t=n with a non-number should fail")
		}
		rows = `<row r="2"><c r="A2" t="n"><v>` + tc.v + `</v></c><c r="B2" t="inlineStr"><is><t>01/01/1900</t></is></c><c r="C2" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D2" t="inlineStr"><is><t>ITA</t></is></c><c r="E2" t="inlineStr"><is><t>Z110</t></is></c></row>`
		got, err := parseMAECI(t, rows, "")
		if err != nil || len(got) != 1 || got[0] != "Z110|"+tc.want {
			t.Errorf("%s: got %v, %v; want name %q", tc.v, got, err, tc.want)
		}
	}
}

func TestXLSXUnknownCellTypeFailsNamingTheCell(t *testing.T) {
	for _, typ := range []string{"b", "e", "d", "z"} {
		rows := `<row r="2"><c r="A2" t="inlineStr"><is><t>x</t></is></c><c r="B7" t="` + typ + `"><v>1</v></c></row>`
		_, err := parseMAECI(t, rows, "")
		var se *sources.SourceError
		if !errors.As(err, &se) || !strings.Contains(err.Error(), "B7") {
			t.Errorf("t=%q: err = %v, want a SourceError naming B7", typ, err)
		}
	}
}

func TestXLSXRejectsBytesThatAreNotAWorkbook(t *testing.T) {
	var se *sources.SourceError
	if _, err := sources.ParseMAECIStatiEsteri([]byte("not a zip")); !errors.As(err, &se) {
		t.Fatalf("err = %v", err)
	}
}

func TestXLSXMissingColumnFails(t *testing.T) {
	x := buildXLSX(t, `<row r="1"><c r="A1" t="inlineStr"><is><t>DENOMINAZIONE</t></is></c></row>`, "", nil)
	var se *sources.SourceError
	if _, err := sources.ParseMAECIStatiEsteri(x); !errors.As(err, &se) || !strings.Contains(se.Reason, "DATAINIZIOVALIDITA") {
		t.Fatalf("err = %v", err)
	}
}
