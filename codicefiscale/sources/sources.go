// Package sources turns the downloaded birthplace sources into a
// codicefiscale.Dataset (ADR-0011). It uses only the standard library, MAECI's
// XLSX included, and does no I/O of its own: source bytes in, records out.
// Downloading is the caller's job.
//
//   - ParseANPRComuni: ANPR's comuni archive CSV.
//   - ParseISTATSuppressedComuni: ISTAT report 128, one or more JSON pages.
//   - ParseMAECIStatiEsteri: MAECI's stati-esteri XLSX.
//   - ParseISTATHistoricalCountries: ISTAT report 469.
//   - RetiredBirthPlaces: the fixed list of retired codes (ADR-0004).
//   - BuildDataset: merges all of the above by source priority (ADR-0006,
//     ADR-0007).
//
// Rows whose codes do not parse are skipped, never fatal.
package sources

import (
	"fmt"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// Source names, used as the keys of a dataset header's Sources and in
// SourceError.Source.
const (
	// ANPRComuni is ANPR's comuni archive.
	ANPRComuni = "anpr_comuni"
	// ISTATSuppressedComuni is ISTAT's suppressed-comuni report (128).
	ISTATSuppressedComuni = "istat_suppressed_comuni"
	// MAECIStatiEsteri is MAECI's stati-esteri table.
	MAECIStatiEsteri = "maeci_stati_esteri"
	// ISTATHistoricalCountries is ISTAT's historical foreign-countries report
	// (469).
	ISTATHistoricalCountries = "istat_historical_countries"
)

// PHPParityVersion is the PHP package version whose behaviour a built dataset
// follows; it is recorded as the header's PHPParityVersion.
const PHPParityVersion = "3.3.0"

var (
	// domesticValidFrom: ISTAT gives no institution date; ANPR's archive
	// starts here.
	domesticValidFrom = codicefiscale.Date{Year: 1861, Month: 3, Day: 17}
	// foreignValidFrom: no source gives validity dates for foreign codes, so
	// every foreign era is maximally wide from here.
	foreignValidFrom = codicefiscale.Date{Year: 1900, Month: 1, Day: 1}
)

// SourceError says that a source file as a whole is unusable: not the
// expected format, a missing column, a bad date, an XLSX cell of an
// unsupported type. A single row with an unparseable code never produces it;
// that row is skipped.
type SourceError struct {
	// Source names the source, e.g. ANPRComuni.
	Source string
	// Reason says what is wrong with it.
	Reason string
	// Err is the underlying error, if any.
	Err error
}

func (e *SourceError) Error() string {
	return fmt.Sprintf("codicefiscale/sources: invalid %s source: %s", e.Source, e.Reason)
}

// Unwrap returns the underlying error.
func (e *SourceError) Unwrap() error { return e.Err }

func newSourceError(source, format string, args ...any) *SourceError {
	return &SourceError{Source: source, Reason: fmt.Sprintf(format, args...)}
}
