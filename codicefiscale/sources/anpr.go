package sources

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"time"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// anprStillActive is the DATACESSAZIONE sentinel for a comune still in
// existence.
const anprStillActive = "9999-12-31"

// ParseANPRComuni parses ANPR's comuni archive CSV into one domestic
// birthplace per row.
//
// DATACESSAZIONE is the last valid day in the source, while a birthplace's
// ValidTo is exclusive, so it becomes the following day; the 9999-12-31
// sentinel becomes an open end. Rows whose CODCATASTALE is not a birthplace
// code (ANPR's ND placeholder) are skipped. Rows come back in file order, with
// no de-duplication.
//
// It returns a *SourceError when the file has no header, lacks a required
// column, has a row with a different number of columns than the header, or has
// an unparseable date.
func ParseANPRComuni(data []byte) ([]codicefiscale.BirthPlace, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(data))
	header, err := r.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, newSourceError(ANPRComuni, "no header row")
		}
		return nil, &SourceError{Source: ANPRComuni, Reason: err.Error(), Err: err}
	}
	column := func(name string) (int, error) {
		i := slices.Index(header, name)
		if i < 0 {
			return 0, newSourceError(ANPRComuni, "no %s column", name)
		}
		return i, nil
	}
	var cols [6]int
	for i, name := range [...]string{"DATAISTITUZIONE", "DATACESSAZIONE", "CODISTAT", "CODCATASTALE", "DENOMINAZIONE_IT", "SIGLAPROVINCIA"} {
		if cols[i], err = column(name); err != nil {
			return nil, err
		}
	}
	from, to, istat, cadastral, name, province := cols[0], cols[1], cols[2], cols[3], cols[4], cols[5]

	var places []codicefiscale.BirthPlace
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			return places, nil
		}
		if err != nil {
			return nil, &SourceError{Source: ANPRComuni, Reason: err.Error(), Err: err}
		}
		code, err := codicefiscale.ParseBirthPlaceCode(record[cadastral])
		if err != nil {
			continue
		}
		date := func(text, what string) (codicefiscale.Date, error) {
			d, err := codicefiscale.ParseDate(text)
			if err != nil {
				return d, newSourceError(ANPRComuni, "%q is not a valid %s date", text, what)
			}
			return d, nil
		}
		var validTo *codicefiscale.Date
		if record[to] != anprStillActive {
			last, err := date(record[to], "DATACESSAZIONE")
			if err != nil {
				return nil, err
			}
			next := nextDay(last)
			validTo = &next
		}
		validFrom, err := date(record[from], "DATAISTITUZIONE")
		if err != nil {
			return nil, err
		}
		place, err := newDomestic(code, record[name], record[province], record[istat], validFrom, validTo)
		if err != nil {
			return nil, &SourceError{Source: ANPRComuni, Reason: err.Error(), Err: err}
		}
		places = append(places, place)
	}
}

// newDomestic builds a domestic record, with no ISTAT code when istat is
// empty.
func newDomestic(code codicefiscale.BirthPlaceCode, name, province, istat string, from codicefiscale.Date, to *codicefiscale.Date) (codicefiscale.BirthPlace, error) {
	if istat == "" {
		return codicefiscale.NewDomesticBirthPlaceWithoutISTAT(code, name, province, from, to)
	}
	return codicefiscale.NewDomesticBirthPlace(code, name, province, istat, from, to)
}

func nextDay(d codicefiscale.Date) codicefiscale.Date {
	t := time.Date(d.Year, d.Month, d.Day+1, 0, 0, 0, 0, time.UTC)
	return codicefiscale.Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}
