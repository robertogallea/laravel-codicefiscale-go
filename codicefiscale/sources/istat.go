package sources

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// resultset decodes a {"resultset": [...rows]} document.
func resultset(source string, data []byte) ([]any, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, &SourceError{Source: source, Reason: err.Error(), Err: err}
	}
	rows, ok := doc["resultset"].([]any)
	if !ok {
		return nil, newSourceError(source, `no "resultset" array`)
	}
	return rows, nil
}

// field is a string field of a row, trimmed of whitespace including
// non-breaking spaces (Z501's COD_AT is "Z501 "); empty when absent or
// not a string.
func field(row any, key string) string {
	obj, _ := row.(map[string]any)
	s, _ := obj[key].(string)
	return strings.TrimFunc(s, unicode.IsSpace)
}

// ParseISTATSuppressedComuni parses one or more pages of ISTAT's
// suppressed-comuni report 128 (the "Elenco comuni soppressi e non
// ricostituiti"), each a {"resultset": [...]} JSON document. A single complete
// download is one page; a paged download is the pages in order. Detecting a
// page cut short is the downloader's job.
//
// Each code becomes one era from 1861-03-17 to the suppression date
// (DATA_INIZIO_AMMINISTRATIVA, already exclusive). A comune split between
// successors appears once per successor; the first row wins. Rows with an
// unparseable code or date are skipped.
//
// The result holds every code in the report, including ones ANPR also
// carries; BuildDataset lets ANPR win those (ADR-0007).
//
// It returns a *SourceError when a page is not JSON or has no resultset array.
func ParseISTATSuppressedComuni(pages ...[]byte) ([]codicefiscale.BirthPlace, error) {
	seen := map[codicefiscale.BirthPlaceCode]bool{}
	var places []codicefiscale.BirthPlace
	for _, page := range pages {
		rows, err := resultset(ISTATSuppressedComuni, page)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			code, err := codicefiscale.ParseBirthPlaceCode(field(row, "COD_CATASTO"))
			if err != nil {
				continue
			}
			end := field(row, "DATA_INIZIO_AMMINISTRATIVA")
			if len(end) > 10 {
				end = end[:10]
			}
			validTo, err := codicefiscale.ParseDate(end)
			if err != nil {
				continue
			}
			if seen[code] {
				continue
			}
			seen[code] = true
			place, err := newDomestic(code, field(row, "COMUNE"), field(row, "SIGLA_UTS"), field(row, "PRO_COM_T"), domesticValidFrom, &validTo)
			if err != nil {
				return nil, &SourceError{Source: ISTATSuppressedComuni, Reason: err.Error(), Err: err}
			}
			places = append(places, place)
		}
	}
	return places, nil
}

// ISTATCountries holds the rows of ISTAT's report 469, split by whether the
// entity still exists.
type ISTATCountries struct {
	// Current holds entities that still exist (TIPO_PAESE "Stato",
	// "Territorio", "Territorio/Altro").
	Current []codicefiscale.BirthPlace
	// Historical holds ceased entities ("Stato storico", "Territorio
	// storico"). Where MAECI reassigned such a code to a successor, the codice
	// fiscale still means the historical entity (Z501 is Antille olandesi), so
	// these rows win over MAECI's (ADR-0006).
	Historical []codicefiscale.BirthPlace
}

// ParseISTATHistoricalCountries parses ISTAT's report 469 "Storico Paesi
// esteri". Rows whose COD_AT or ISO_3166_ALPHA3 does not parse are skipped.
// Every era is maximally wide: from 1900-01-01, open-ended.
//
// It returns a *SourceError when the document is not JSON or has no resultset
// array.
func ParseISTATHistoricalCountries(data []byte) (ISTATCountries, error) {
	var out ISTATCountries
	rows, err := resultset(ISTATHistoricalCountries, data)
	if err != nil {
		return out, err
	}
	for _, row := range rows {
		code, err1 := codicefiscale.ParseBirthPlaceCode(field(row, "COD_AT"))
		country, err2 := codicefiscale.ParseCountryCode(field(row, "ISO_3166_ALPHA3"))
		if err1 != nil || err2 != nil {
			continue
		}
		place, err := codicefiscale.NewForeignBirthPlace(code, field(row, "DENOMINAZIONE_IT"), country, foreignValidFrom, nil)
		if err != nil {
			return out, &SourceError{Source: ISTATHistoricalCountries, Reason: err.Error(), Err: err}
		}
		switch field(row, "TIPO_PAESE") {
		case "Stato storico", "Territorio storico":
			out.Historical = append(out.Historical, place)
		default:
			out.Current = append(out.Current, place)
		}
	}
	return out, nil
}
