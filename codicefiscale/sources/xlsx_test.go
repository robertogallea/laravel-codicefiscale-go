package sources_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strconv"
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

const maeciRowCells = `<c t="inlineStr"><is><t>DENOMINAZIONE</t></is></c><c t="inlineStr"><is><t>DATAINIZIOVALIDITA</t></is></c><c t="inlineStr"><is><t>DATAFINEVALIDITA</t></is></c><c t="inlineStr"><is><t>CODISO3166_1_ALPHA3</t></is></c><c t="inlineStr"><is><t>CODAT</t></is></c>`

func parseSheetXML(t *testing.T, sheetXML string) ([]string, error) {
	t.Helper()
	places, err := sources.ParseMAECIStatiEsteri(buildXLSX(t, sheetXML, "", nil))
	var out []string
	for _, p := range places {
		out = append(out, describe(p))
	}
	return out, err
}

func TestXLSXCellsAndRowsWithoutReferencesFollowOnFromThePreviousOne(t *testing.T) {
	sheet := `<row>` + maeciRowCells + `</row>` +
		`<row><c t="inlineStr"><is><t>Albania</t></is></c><c t="inlineStr"><is><t>01/01/1900</t></is></c><c t="inlineStr"><is><t>31/12/9999</t></is></c><c t="inlineStr"><is><t>ALB</t></is></c><c t="inlineStr"><is><t>Z100</t></is></c></row>`
	got, err := parseSheetXML(t, sheet)
	if err != nil || len(got) != 1 || got[0] != "Z100|Albania|1900-01-01|open" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestXLSXGridStartsAtTheFirstOccupiedRowAndColumn(t *testing.T) {
	// Header at C3:G3, data in row 4, with empty cells above and to the left.
	cells := func(r int, texts ...string) string {
		var sb strings.Builder
		for i, s := range texts {
			sb.WriteString(`<c r="` + string(rune('C'+i)) + strconv.Itoa(r) + `" t="inlineStr"><is><t>` + s + `</t></is></c>`)
		}
		return sb.String()
	}
	sheet := `<row r="1"><c r="A1" t="str"/><c r="B1"><v></v></c><c r="C1" t="s"><v></v></c><c r="D1" t="inlineStr"><is></is></c></row>` +
		`<row r="3">` + cells(3, "DENOMINAZIONE", "DATAINIZIOVALIDITA", "DATAFINEVALIDITA", "CODISO3166_1_ALPHA3", "CODAT") + `</row>` +
		`<row r="4">` + cells(4, "Albania", "01/01/1900", "31/12/9999", "ALB", "Z100") + `</row>`
	got, err := parseSheetXML(t, sheet)
	if err != nil || len(got) != 1 || got[0] != "Z100|Albania|1900-01-01|open" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestXLSXUntypedNonNumericValueIsKeptAsText(t *testing.T) {
	rows := `<row r="2"><c r="A2"><v>Albania</v></c><c r="B2" t="inlineStr"><is><t>01/01/1900</t></is></c><c r="C2" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D2" t="inlineStr"><is><t>ALB</t></is></c><c r="E2" t="inlineStr"><is><t>Z100</t></is></c></row>`
	got, err := parseMAECI(t, rows, "")
	if err != nil || len(got) != 1 || got[0] != "Z100|Albania" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestXLSXSharedStringIndexPastTheEndFails(t *testing.T) {
	rows := `<row r="2"><c r="A2" t="s"><v>1</v></c></row>`
	_, err := parseMAECI(t, rows, `<si><t>only</t></si>`)
	var se *sources.SourceError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "A2") {
		t.Fatalf("err = %v, want a SourceError naming A2", err)
	}
}

func TestXLSXUnknownTypeNamesAReferencelessCellByItsPosition(t *testing.T) {
	// The 27th cell of the second row: AA2.
	sheet := `<row r="1"><c t="inlineStr"><is><t>x</t></is></c></row><row>` + strings.Repeat(`<c/>`, 26) + `<c t="b"><v>1</v></c></row>`
	_, err := parseSheetXML(t, sheet)
	if err == nil || !strings.Contains(err.Error(), "AA2") {
		t.Fatalf("err = %v, want it to name AA2", err)
	}
}

func TestXLSXReadsColumnsPastZ(t *testing.T) {
	// DENOMINAZIONE sits in AA, with a junk cell in Z written after it.
	h := func(r, col string, text string) string {
		return `<c r="` + col + r + `" t="inlineStr"><is><t>` + text + `</t></is></c>`
	}
	row := func(r string, name, from, to, iso, code string) string {
		return `<row r="` + r + `">` + h(r, "B", from) + h(r, "C", to) + h(r, "D", iso) + h(r, "E", code) + h(r, "AA", name) + h(r, "Z", "junk") + `</row>`
	}
	sheet := row("1", "DENOMINAZIONE", "DATAINIZIOVALIDITA", "DATAFINEVALIDITA", "CODISO3166_1_ALPHA3", "CODAT") +
		row("2", "Albania", "01/01/1900", "31/12/9999", "ALB", "Z100")
	got, err := parseSheetXML(t, sheet)
	if err != nil || len(got) != 1 || got[0] != "Z100|Albania|1900-01-01|open" {
		t.Fatalf("got %v, %v", got, err)
	}
}

// rewriteZip rebuilds a workbook with each entry's name and content passed
// through f.
func rewriteZip(t *testing.T, data []byte, f func(name, content string) (string, string)) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, zf := range zr.File {
		rc, err := zf.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		name, content := f(zf.Name, string(b))
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(content))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func albaniaWorkbook(t *testing.T) []byte {
	row := `<row r="2"><c r="A2" t="inlineStr"><is><t>Albania</t></is></c><c r="B2" t="inlineStr"><is><t>01/01/1900</t></is></c><c r="C2" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D2" t="inlineStr"><is><t>ALB</t></is></c><c r="E2" t="inlineStr"><is><t>Z100</t></is></c></row>`
	return buildXLSX(t, maeciHeader+row, "", nil)
}

func TestXLSXReadsArchiveEntriesNamedWithALeadingSlash(t *testing.T) {
	x := rewriteZip(t, albaniaWorkbook(t), func(name, content string) (string, string) { return "/" + name, content })
	places, err := sources.ParseMAECIStatiEsteri(x)
	if err != nil || len(places) != 1 {
		t.Fatalf("places = %v, err = %v", places, err)
	}
}

func TestXLSXResolvesAbsoluteRelationshipTargetsFromTheArchiveRoot(t *testing.T) {
	x := rewriteZip(t, albaniaWorkbook(t), func(name, content string) (string, string) {
		return name, strings.Replace(content, `Target="worksheets/data.xml"`, `Target="/xl/worksheets/data.xml"`, 1)
	})
	places, err := sources.ParseMAECIStatiEsteri(x)
	if err != nil || len(places) != 1 {
		t.Fatalf("places = %v, err = %v", places, err)
	}
}

func TestXLSXRejectsASignedDatePart(t *testing.T) {
	rows := `<row r="2"><c r="A2" t="inlineStr"><is><t>Albania</t></is></c><c r="B2" t="inlineStr"><is><t>+1/01/1900</t></is></c><c r="C2" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D2" t="inlineStr"><is><t>ALB</t></is></c><c r="E2" t="inlineStr"><is><t>Z100</t></is></c></row>`
	_, err := parseMAECI(t, rows, "")
	var se *sources.SourceError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, want a SourceError", err)
	}
}

func TestXLSXSharedStringsIgnorePhoneticRuns(t *testing.T) {
	rows := `<row r="2"><c r="A2" t="s"><v>0</v></c><c r="B2" t="inlineStr"><is><t>01/01/1900</t></is></c><c r="C2" t="inlineStr"><is><t>31/12/9999</t></is></c><c r="D2" t="inlineStr"><is><t>ALB</t></is></c><c r="E2" t="inlineStr"><is><t>Z100</t></is></c></row>`
	got, err := parseMAECI(t, rows, `<si><r><t>Alba</t></r><r><t>nia</t></r><rPh sb="0" eb="1"><t>ignored</t></rPh></si>`)
	if err != nil || len(got) != 1 || got[0] != "Z100|Albania" {
		t.Fatalf("got %v, %v", got, err)
	}
}
