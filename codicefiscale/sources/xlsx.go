package sources

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"strconv"
	"strings"
)

// A minimal XLSX reader: just enough of the format for MAECI's one sheet
// (ADR-0011). It reads the first sheet of the workbook as rows of text, from
// archive/zip and encoding/xml alone.
//
// Supported cells are shared strings (t="s", rich-text runs included), inline
// strings (t="inlineStr"), formula strings (t="str") and numbers (no t, or
// t="n"). Any other type is an error naming the cell, so a changed file fails
// loudly instead of importing wrong data.

// maxPartSize bounds how much of one archive entry is read.
const maxPartSize = 256 << 20

const (
	workbookPath = "xl/workbook.xml"
	relsPath     = "xl/_rels/workbook.xml.rels"
	sstPath      = "xl/sharedStrings.xml"
)

// readFirstSheet returns the rows of the workbook's first sheet. Like
// calamine, it drops empty cells: the grid starts at the first row and column
// holding a value, missing cells inside it read as "", and blank rows inside
// it are kept.
func readFirstSheet(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("not an xlsx file: %w", err)
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[strings.TrimPrefix(f.Name, "/")] = f
	}
	open := func(name string) ([]byte, error) {
		f, ok := files[name]
		if !ok {
			return nil, fmt.Errorf("%s is missing", name)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		b, err := io.ReadAll(io.LimitReader(rc, maxPartSize))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", name, err)
		}
		return b, nil
	}

	workbook, err := open(workbookPath)
	if err != nil {
		return nil, err
	}
	rid, err := firstSheetRelID(workbook)
	if err != nil {
		return nil, err
	}
	rels, err := open(relsPath)
	if err != nil {
		return nil, err
	}
	sheetTarget, sstTarget, err := resolveRels(rels, rid)
	if err != nil {
		return nil, err
	}

	var shared []string
	if sstTarget == "" {
		sstTarget = sstPath
	}
	if _, ok := files[sstTarget]; ok {
		b, err := open(sstTarget)
		if err != nil {
			return nil, err
		}
		if shared, err = parseSharedStrings(b); err != nil {
			return nil, err
		}
	}

	sheet, err := open(sheetTarget)
	if err != nil {
		return nil, err
	}
	return parseSheet(sheet, shared)
}

func attr(e xml.StartElement, local string) (string, bool) {
	for _, a := range e.Attr {
		if a.Name.Local == local && a.Name.Space == "" {
			return a.Value, true
		}
	}
	return "", false
}

// relAttr returns the r:id attribute: local name "id" in a namespace.
func relAttr(e xml.StartElement) (string, bool) {
	for _, a := range e.Attr {
		if a.Name.Local == "id" && a.Name.Space != "" {
			return a.Value, true
		}
	}
	return "", false
}

func firstSheetRelID(workbook []byte) (string, error) {
	d := xml.NewDecoder(bytes.NewReader(workbook))
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return "", errors.New("the workbook has no sheet")
		}
		if err != nil {
			return "", fmt.Errorf("reading %s: %w", workbookPath, err)
		}
		if e, ok := tok.(xml.StartElement); ok && e.Name.Local == "sheet" {
			id, ok := relAttr(e)
			if !ok {
				return "", errors.New("the first sheet has no relationship id")
			}
			return id, nil
		}
	}
}

// resolveRels finds the part the relationship id points at, and the shared
// strings part when the relationships name one.
func resolveRels(rels []byte, rid string) (sheet, sst string, err error) {
	d := xml.NewDecoder(bytes.NewReader(rels))
	base := path.Dir(path.Dir(relsPath)) // the folder holding the workbook
	resolve := func(target string) string {
		if rest, ok := strings.CutPrefix(target, "/"); ok {
			return path.Clean(rest)
		}
		return path.Join(base, target)
	}
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", "", fmt.Errorf("reading %s: %w", relsPath, err)
		}
		e, ok := tok.(xml.StartElement)
		if !ok || e.Name.Local != "Relationship" {
			continue
		}
		id, _ := attr(e, "Id")
		target, _ := attr(e, "Target")
		typ, _ := attr(e, "Type")
		if id == rid {
			sheet = resolve(target)
		}
		if strings.HasSuffix(typ, "/sharedStrings") {
			sst = resolve(target)
		}
	}
	if sheet == "" {
		return "", "", fmt.Errorf("no relationship %q for the first sheet", rid)
	}
	return sheet, sst, nil
}

// richText reads the element d just opened (start) up to its end and returns
// the text of its <t> elements, whether directly inside or inside <r> runs;
// phonetic runs (<rPh>) are left out. found is false when there was no <t>.
func richText(d *xml.Decoder, start xml.StartElement) (text string, found bool, err error) {
	var sb strings.Builder
	var stack []string
	depthOf := func(name string) bool {
		for _, s := range stack {
			if s == name {
				return true
			}
		}
		return false
	}
	inT := false
	for {
		tok, err := d.Token()
		if err != nil {
			return "", false, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" && !depthOf("rPh") {
				inT, found = true, true
			}
			stack = append(stack, t.Name.Local)
		case xml.EndElement:
			if len(stack) == 0 {
				return sb.String(), found, nil // the end of start itself
			}
			if t.Name.Local == "t" {
				inT = false
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if inT {
				sb.Write(t)
			}
		}
	}
}

func parseSharedStrings(data []byte) ([]string, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var out []string
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", sstPath, err)
		}
		if e, ok := tok.(xml.StartElement); ok && e.Name.Local == "si" {
			text, _, err := richText(d, e)
			if err != nil {
				return nil, fmt.Errorf("reading %s: %w", sstPath, err)
			}
			out = append(out, text)
		}
	}
}

type cell struct {
	row, col int
	text     string
}

// splitRef parses a cell reference such as B7 into zero-based column and row.
func splitRef(ref string) (col, row int, ok bool) {
	i := 0
	for ; i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z'; i++ {
		col = col*26 + int(ref[i]-'A'+1)
		if col > 1<<20 {
			return 0, 0, false
		}
	}
	n, err := strconv.Atoi(ref[i:])
	if i == 0 || err != nil || n < 1 || n > 1<<24 {
		return 0, 0, false
	}
	return col - 1, n - 1, true
}

// formatNumber writes a number as Rust's Display for f64 does, which is what
// calamine's Data gives: the shortest text that reads back as the same value,
// never in exponent form.
func formatNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func parseSheet(data []byte, shared []string) ([][]string, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var cells []cell
	row, nextCol := -1, 0
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading the sheet: %w", err)
		}
		e, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch e.Name.Local {
		case "row":
			if r, ok := attr(e, "r"); ok {
				if n, err := strconv.Atoi(r); err == nil && n >= 1 {
					row = n - 1
				} else {
					row++
				}
			} else {
				row++
			}
			nextCol = 0
		case "c":
			ref, _ := attr(e, "r")
			c, r := nextCol, row
			if col, rw, ok := splitRef(ref); ok {
				c, r = col, rw
			} else if row < 0 {
				r = 0
			}
			if ref == "" {
				ref = columnName(c) + strconv.Itoa(r+1)
			}
			typ, _ := attr(e, "t")
			text, present, err := readCell(d, e, ref, typ, shared)
			if err != nil {
				return nil, err
			}
			nextCol = c + 1
			if present {
				cells = append(cells, cell{row: r, col: c, text: text})
			}
		}
	}
	return grid(cells), nil
}

func columnName(col int) string {
	var b []byte
	for n := col + 1; n > 0; n = (n - 1) / 26 {
		b = append([]byte{byte('A' + (n-1)%26)}, b...)
	}
	return string(b)
}

// readCell reads the <c> element d just opened and returns its text. present
// is false for an empty cell.
func readCell(d *xml.Decoder, start xml.StartElement, ref, typ string, shared []string) (text string, present bool, err error) {
	var v strings.Builder
	var inline string
	var hasV, hasInline bool
	depth := 0
	for done := false; !done; {
		tok, err := d.Token()
		if err != nil {
			return "", false, fmt.Errorf("reading cell %s: %w", ref, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch {
			case depth == 0 && t.Name.Local == "v":
				hasV = true
				inV := 1
				for inV > 0 {
					tk, err := d.Token()
					if err != nil {
						return "", false, fmt.Errorf("reading cell %s: %w", ref, err)
					}
					switch x := tk.(type) {
					case xml.StartElement:
						inV++
					case xml.EndElement:
						inV--
					case xml.CharData:
						if inV == 1 {
							v.Write(x)
						}
					}
				}
			case depth == 0 && t.Name.Local == "is":
				s, found, err := richText(d, t)
				if err != nil {
					return "", false, fmt.Errorf("reading cell %s: %w", ref, err)
				}
				inline, hasInline = s, found
			default:
				depth++ // <f> and anything else: skipped, with its children
			}
		case xml.EndElement:
			if depth == 0 {
				done = true
			} else {
				depth--
			}
		}
	}
	value := v.String()
	switch typ {
	case "", "n":
		if !hasV || value == "" {
			return "", false, nil
		}
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			if typ == "" {
				return value, true, nil // no type: keep it as text
			}
			return "", false, fmt.Errorf("cell %s holds %q, which is not a number", ref, value)
		}
		return formatNumber(f), true, nil
	case "s":
		if !hasV || value == "" {
			return "", false, nil
		}
		i, err := strconv.Atoi(value)
		if err != nil || i < 0 || i >= len(shared) {
			return "", false, fmt.Errorf("cell %s points at shared string %q, which does not exist", ref, value)
		}
		return shared[i], true, nil
	case "str":
		if !hasV {
			return "", false, nil
		}
		return value, true, nil
	case "inlineStr":
		if !hasInline {
			return "", false, nil
		}
		return inline, true, nil
	default:
		return "", false, fmt.Errorf("cell %s has the unsupported type %q (only shared strings, inline strings, formula strings and numbers are read)", ref, typ)
	}
}

// grid lays cells out as dense rows starting at the first occupied row and
// column.
func grid(cells []cell) [][]string {
	if len(cells) == 0 {
		return nil
	}
	minRow, maxRow, minCol, maxCol := cells[0].row, cells[0].row, cells[0].col, cells[0].col
	for _, c := range cells {
		minRow, maxRow = min(minRow, c.row), max(maxRow, c.row)
		minCol, maxCol = min(minCol, c.col), max(maxCol, c.col)
	}
	width := maxCol - minCol + 1
	rows := make([][]string, maxRow-minRow+1)
	for i := range rows {
		rows[i] = make([]string, width)
	}
	for _, c := range cells {
		rows[c.row-minRow][c.col-minCol] = c.text
	}
	return rows
}
