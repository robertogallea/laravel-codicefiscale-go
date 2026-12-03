package sources

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// maeciStillActive is the prefix of a DATAFINEVALIDITA that is still in force.
const maeciStillActive = "31/12/9999"

// maeciDate parses "dd/mm/yyyy hh:mm:ss", of which only the date part counts.
func maeciDate(text string) (codicefiscale.Date, error) {
	bad := newSourceError(MAECIStatiEsteri, "%q is not a valid stati-esteri date", text)
	if len(text) < 10 {
		return codicefiscale.Date{}, bad
	}
	var n [3]int
	for i, part := range [...]string{text[6:10], text[3:5], text[0:2]} {
		v, err := strconv.Atoi(part)
		if err != nil || part[0] == '+' || part[0] == '-' {
			return codicefiscale.Date{}, bad
		}
		n[i] = v
	}
	d := codicefiscale.Date{Year: n[0], Month: time.Month(n[1]), Day: n[2]}
	if !d.IsValid() {
		return d, bad
	}
	return d, nil
}

// ParseMAECIStatiEsteri parses MAECI's stati-esteri table (the first sheet of
// the XLSX) into one foreign birthplace per row, with the era the row states.
// The 31/12/9999 sentinel end date becomes an open end.
//
// Rows with no CODAT, a CODAT that is not a birthplace code, or a
// CODISO3166_1_ALPHA3 that is not a country code (special administrative
// categories, Italy itself) are skipped. Rows shorter than the header read as
// empty cells.
//
// It returns a *SourceError when the bytes are not an XLSX, an XLSX cell has
// an unsupported type (the error names the cell), there is no sheet or header
// row, a required column is missing, or a kept row has an unparseable date.
func ParseMAECIStatiEsteri(xlsx []byte) ([]codicefiscale.BirthPlace, error) {
	rows, err := readFirstSheet(xlsx)
	if err != nil {
		return nil, &SourceError{Source: MAECIStatiEsteri, Reason: err.Error(), Err: err}
	}
	if len(rows) == 0 {
		return nil, newSourceError(MAECIStatiEsteri, "no header row")
	}
	header := rows[0]
	var cols [5]int
	for i, name := range [...]string{"DENOMINAZIONE", "DATAINIZIOVALIDITA", "DATAFINEVALIDITA", "CODISO3166_1_ALPHA3", "CODAT"} {
		if cols[i] = slices.Index(header, name); cols[i] < 0 {
			return nil, newSourceError(MAECIStatiEsteri, "no %s column", name)
		}
	}
	name, from, to, iso, cadastral := cols[0], cols[1], cols[2], cols[3], cols[4]

	var places []codicefiscale.BirthPlace
	for _, row := range rows[1:] {
		text := func(i int) string {
			if i < len(row) {
				return row[i]
			}
			return ""
		}
		code, err1 := codicefiscale.ParseBirthPlaceCode(text(cadastral))
		country, err2 := codicefiscale.ParseCountryCode(text(iso))
		if err1 != nil || err2 != nil {
			continue
		}
		validFrom, err := maeciDate(text(from))
		if err != nil {
			return nil, err
		}
		var validTo *codicefiscale.Date
		if end := text(to); !strings.HasPrefix(end, maeciStillActive) {
			d, err := maeciDate(end)
			if err != nil {
				return nil, err
			}
			validTo = &d
		}
		place, err := codicefiscale.NewForeignBirthPlace(code, text(name), country, validFrom, validTo)
		if err != nil {
			return nil, &SourceError{Source: MAECIStatiEsteri, Reason: err.Error(), Err: err}
		}
		places = append(places, place)
	}
	return places, nil
}
