package sources

import (
	"cmp"
	"slices"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// A Download is a downloaded source: its content and the day it was
// downloaded.
type Download[T any] struct {
	// Content is the downloaded content.
	Content T
	// DownloadedOn is recorded in the dataset header.
	DownloadedOn codicefiscale.Date
}

// SourceFiles are the four downloaded sources a dataset is built from.
type SourceFiles struct {
	// ANPRComuni is ANPR's comuni archive CSV.
	ANPRComuni Download[[]byte]
	// ISTATSuppressedComuni is ISTAT report 128: one or more JSON pages, in
	// order.
	ISTATSuppressedComuni Download[[][]byte]
	// MAECIStatiEsteri is MAECI's stati-esteri XLSX.
	MAECIStatiEsteri Download[[]byte]
	// ISTATHistoricalCountries is ISTAT report 469 JSON.
	ISTATHistoricalCountries Download[[]byte]
}

// key is the era identity two sources can contest: a later writer replaces an
// earlier one on the same key (ADR-0006).
type key struct {
	code string
	from codicefiscale.Date
}

type eraMap map[key]codicefiscale.BirthPlace

func (m eraMap) upsert(places []codicefiscale.BirthPlace) {
	for _, p := range places {
		m[key{p.Code().String(), p.ValidFrom()}] = p
	}
}

// sorted returns the records ordered by code, then ValidFrom.
func (m eraMap) sorted() []codicefiscale.BirthPlace {
	keys := make([]key, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b key) int {
		return cmp.Or(cmp.Compare(a.code, b.code), a.from.Compare(b.from))
	})
	out := make([]codicefiscale.BirthPlace, len(keys))
	for i, k := range keys {
		out[i] = m[k]
	}
	return out
}

// BuildDataset parses the four sources and merges them, with the fixed retired
// list, into a dataset ordered domestic first, then by code, then by
// ValidFrom.
//
// Domestic: ANPR wins a code outright over ISTAT's suppressed comuni
// (ADR-0007), and both win over the retired list (ADR-0004). Within ANPR, a
// repeated (code, ValidFrom) keeps the last row.
//
// Foreign, as plain upserts on (code, ValidFrom) where the last writer wins:
// the retired list, then ISTAT's current rows, then MAECI, then ISTAT's
// historical rows, so a ceased entity keeps its historical meaning where MAECI
// reassigned its code (Z501 stays Antille olandesi, ADR-0006).
//
// The header's Sources is keyed by ANPRComuni, ISTATSuppressedComuni,
// MAECIStatiEsteri and ISTATHistoricalCountries.
//
// It returns the *SourceError of the first source that cannot be parsed.
func BuildDataset(files SourceFiles) (*codicefiscale.Dataset, error) {
	anpr, err := ParseANPRComuni(files.ANPRComuni.Content)
	if err != nil {
		return nil, err
	}
	suppressed, err := ParseISTATSuppressedComuni(files.ISTATSuppressedComuni.Content...)
	if err != nil {
		return nil, err
	}
	maeci, err := ParseMAECIStatiEsteri(files.MAECIStatiEsteri.Content)
	if err != nil {
		return nil, err
	}
	countries, err := ParseISTATHistoricalCountries(files.ISTATHistoricalCountries.Content)
	if err != nil {
		return nil, err
	}
	var retiredDomestic, retiredForeign []codicefiscale.BirthPlace
	for _, p := range RetiredBirthPlaces() {
		if _, ok := p.(codicefiscale.DomesticBirthPlace); ok {
			retiredDomestic = append(retiredDomestic, p)
		} else {
			retiredForeign = append(retiredForeign, p)
		}
	}

	carried := map[codicefiscale.BirthPlaceCode]bool{}
	for _, p := range anpr {
		carried[p.Code()] = true
	}
	domestic := eraMap{}
	domestic.upsert(anpr)
	for _, supplement := range [][]codicefiscale.BirthPlace{suppressed, retiredDomestic} {
		var fills []codicefiscale.BirthPlace
		for _, p := range supplement {
			if !carried[p.Code()] {
				fills = append(fills, p)
			}
		}
		for _, p := range fills {
			carried[p.Code()] = true
		}
		domestic.upsert(fills)
	}

	foreign := eraMap{}
	for _, writer := range [][]codicefiscale.BirthPlace{retiredForeign, countries.Current, maeci, countries.Historical} {
		foreign.upsert(writer)
	}

	header := codicefiscale.DatasetHeader{
		Sources: map[string]codicefiscale.Date{
			ANPRComuni:               files.ANPRComuni.DownloadedOn,
			ISTATSuppressedComuni:    files.ISTATSuppressedComuni.DownloadedOn,
			MAECIStatiEsteri:         files.MAECIStatiEsteri.DownloadedOn,
			ISTATHistoricalCountries: files.ISTATHistoricalCountries.DownloadedOn,
		},
		PHPParityVersion: PHPParityVersion,
	}
	return codicefiscale.NewDataset(header, append(domestic.sorted(), foreign.sorted()...)), nil
}
