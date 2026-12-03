package codicefiscale

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// DatasetFormatVersion is the dataset file format this package reads and
// writes: the Rust port's format v1 (ADR-0014).
const DatasetFormatVersion = 1

// ErrUnsupportedDatasetFormat is matched, with errors.Is, by the
// *UnsupportedDatasetFormatError that parsing returns.
var ErrUnsupportedDatasetFormat = errors.New("codicefiscale: unsupported birthplace dataset format version")

// UnsupportedDatasetFormatError says that a dataset file declares a format
// version this package does not understand.
type UnsupportedDatasetFormatError struct {
	// Found is the version the file declares.
	Found int
	// Supported is the version this package reads.
	Supported int
}

func (e *UnsupportedDatasetFormatError) Error() string {
	return fmt.Sprintf("codicefiscale: unsupported birthplace dataset format version %d (this version reads %d)", e.Found, e.Supported)
}

// Is reports a match with ErrUnsupportedDatasetFormat.
func (e *UnsupportedDatasetFormatError) Is(target error) bool {
	return target == ErrUnsupportedDatasetFormat
}

// DatasetHeader is the provenance of a dataset. The format version is
// implicit: it is always DatasetFormatVersion when written and checked when
// read.
type DatasetHeader struct {
	// Sources holds the download date of each source, keyed by source name
	// (e.g. anpr_comuni).
	Sources map[string]Date
	// PHPParityVersion is the PHP package version whose behaviour the data
	// and rules follow.
	PHPParityVersion string
}

// A Dataset is every birthplace record plus its provenance, as stored in the
// dataset file. It is immutable.
type Dataset struct {
	header   DatasetHeader
	domestic []BirthPlace
	foreign  []BirthPlace
}

// NewDataset builds a dataset, splitting places into domestic and foreign
// while keeping their relative order. It copies its arguments.
func NewDataset(header DatasetHeader, places []BirthPlace) *Dataset {
	d := &Dataset{header: DatasetHeader{
		Sources:          maps.Clone(header.Sources),
		PHPParityVersion: header.PHPParityVersion,
	}}
	if d.header.Sources == nil {
		d.header.Sources = map[string]Date{}
	}
	for _, p := range places {
		if _, ok := p.(DomesticBirthPlace); ok {
			d.domestic = append(d.domestic, p)
		} else {
			d.foreign = append(d.foreign, p)
		}
	}
	return d
}

// Header returns a copy of the provenance header.
func (d *Dataset) Header() DatasetHeader {
	return DatasetHeader{Sources: maps.Clone(d.header.Sources), PHPParityVersion: d.header.PHPParityVersion}
}

// Places yields every record, domestic first.
func (d *Dataset) Places() iter.Seq[BirthPlace] {
	return func(yield func(BirthPlace) bool) {
		for _, list := range [][]BirthPlace{d.domestic, d.foreign} {
			for _, p := range list {
				if !yield(p) {
					return
				}
			}
		}
	}
}

// Repository builds an in-memory repository over the records.
func (d *Dataset) Repository() *InMemoryBirthPlaceRepository {
	return NewInMemoryBirthPlaceRepository(slices.Collect(d.Places()))
}

// MarshalDataset serializes d to the dataset file's JSON: compact, in the Rust
// port's field order, with the header's sources in key order, without HTML
// escaping and without a trailing newline.
//
// It writes the document by hand rather than through encoding/json, whose
// string encoding differs from Rust's serde_json (it escapes U+2028 and
// U+2029 unconditionally).
func (d *Dataset) MarshalDataset() []byte {
	var b bytes.Buffer
	b.WriteString(`{"header":{"format_version":`)
	fmt.Fprintf(&b, "%d", DatasetFormatVersion)
	b.WriteString(`,"sources":{`)
	for i, k := range slices.Sorted(maps.Keys(d.header.Sources)) {
		if i > 0 {
			b.WriteByte(',')
		}
		writeString(&b, k)
		b.WriteByte(':')
		writeDate(&b, d.header.Sources[k])
	}
	b.WriteString(`},"php_parity_version":`)
	writeString(&b, d.header.PHPParityVersion)
	b.WriteString(`},"domestic":[`)
	for i, p := range d.domestic {
		if i > 0 {
			b.WriteByte(',')
		}
		writeDomestic(&b, p.(DomesticBirthPlace))
	}
	b.WriteString(`],"foreign":[`)
	for i, p := range d.foreign {
		if i > 0 {
			b.WriteByte(',')
		}
		writeForeign(&b, p.(ForeignBirthPlace))
	}
	b.WriteString(`]}`)
	return b.Bytes()
}

func writeDomestic(b *bytes.Buffer, p DomesticBirthPlace) {
	b.WriteString(`{"code":`)
	writeString(b, p.code.s)
	b.WriteString(`,"name":`)
	writeString(b, p.name)
	b.WriteString(`,"province":`)
	writeString(b, p.province)
	b.WriteString(`,"istat_code":`)
	if p.hasISTAT {
		writeString(b, p.istat)
	} else {
		b.WriteString("null")
	}
	writeEraEnd(b, p.era)
}

func writeForeign(b *bytes.Buffer, p ForeignBirthPlace) {
	b.WriteString(`{"code":`)
	writeString(b, p.code.s)
	b.WriteString(`,"name":`)
	writeString(b, p.name)
	b.WriteString(`,"country_code":`)
	writeString(b, p.country.s)
	writeEraEnd(b, p.era)
}

func writeEraEnd(b *bytes.Buffer, e era) {
	b.WriteString(`,"valid_from":`)
	writeDate(b, e.validFrom)
	b.WriteString(`,"valid_to":`)
	if e.open {
		b.WriteString("null")
	} else {
		writeDate(b, e.validTo)
	}
	b.WriteByte('}')
}

func writeDate(b *bytes.Buffer, d Date) {
	b.WriteByte('"')
	b.WriteString(d.String())
	b.WriteByte('"')
}

// writeString writes s as serde_json does: quotes, backslashes and control
// characters are escaped, everything else is written as is.
func writeString(b *bytes.Buffer, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[r>>4])
			b.WriteByte(hex[r&0xF])
		default:
			b.WriteRune(r) // an invalid byte becomes U+FFFD
		}
	}
	b.WriteByte('"')
}

type fileDTO struct {
	Header   *headerDTO     `json:"header"`
	Domestic *[]domesticDTO `json:"domestic"`
	Foreign  *[]foreignDTO  `json:"foreign"`
}

type headerDTO struct {
	FormatVersion    *int              `json:"format_version"`
	Sources          map[string]string `json:"sources"`
	PHPParityVersion *string           `json:"php_parity_version"`
}

type domesticDTO struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Province  string  `json:"province"`
	IstatCode *string `json:"istat_code"`
	ValidFrom string  `json:"valid_from"`
	ValidTo   *string `json:"valid_to"`
}

type foreignDTO struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	CountryCode string  `json:"country_code"`
	ValidFrom   string  `json:"valid_from"`
	ValidTo     *string `json:"valid_to"`
}

func invalidDataset(format string, args ...any) error {
	return fmt.Errorf("codicefiscale: invalid birthplace dataset: "+format, args...)
}

// ParseDataset parses the dataset file's JSON. A file declaring another
// format version is rejected, before anything else is read, with an
// *UnsupportedDatasetFormatError.
func ParseDataset(data []byte) (*Dataset, error) {
	var probe struct {
		Header struct {
			FormatVersion *int `json:"format_version"`
		} `json:"header"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, invalidDataset("%w", err)
	}
	if probe.Header.FormatVersion == nil {
		return nil, invalidDataset("missing header.format_version")
	}
	if v := *probe.Header.FormatVersion; v != DatasetFormatVersion {
		return nil, &UnsupportedDatasetFormatError{Found: v, Supported: DatasetFormatVersion}
	}
	var f fileDTO
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, invalidDataset("%w", err)
	}
	if f.Header == nil || f.Header.PHPParityVersion == nil || f.Header.Sources == nil || f.Domestic == nil || f.Foreign == nil {
		return nil, invalidDataset("missing header, sources, php_parity_version, domestic or foreign")
	}
	d := &Dataset{header: DatasetHeader{
		Sources:          make(map[string]Date, len(f.Header.Sources)),
		PHPParityVersion: *f.Header.PHPParityVersion,
	}}
	for k, v := range f.Header.Sources {
		date, err := ParseDate(v)
		if err != nil {
			return nil, invalidDataset("source %q: %w", k, err)
		}
		d.header.Sources[k] = date
	}
	for i, r := range *f.Domestic {
		p, err := r.place()
		if err != nil {
			return nil, invalidDataset("domestic record %d: %w", i, err)
		}
		d.domestic = append(d.domestic, p)
	}
	for i, r := range *f.Foreign {
		p, err := r.place()
		if err != nil {
			return nil, invalidDataset("foreign record %d: %w", i, err)
		}
		d.foreign = append(d.foreign, p)
	}
	return d, nil
}

func parseEra(code, validFrom string, validTo *string) (BirthPlaceCode, Date, *Date, error) {
	c, err := ParseBirthPlaceCode(code)
	if err != nil {
		return c, Date{}, nil, err
	}
	from, err := ParseDate(validFrom)
	if err != nil {
		return c, from, nil, err
	}
	if validTo == nil {
		return c, from, nil, nil
	}
	to, err := ParseDate(*validTo)
	return c, from, &to, err
}

func (r domesticDTO) place() (BirthPlace, error) {
	code, from, to, err := parseEra(r.Code, r.ValidFrom, r.ValidTo)
	if err != nil {
		return nil, err
	}
	if r.IstatCode == nil {
		return NewDomesticBirthPlaceWithoutISTAT(code, r.Name, r.Province, from, to)
	}
	return NewDomesticBirthPlace(code, r.Name, r.Province, *r.IstatCode, from, to)
}

func (r foreignDTO) place() (BirthPlace, error) {
	code, from, to, err := parseEra(r.Code, r.ValidFrom, r.ValidTo)
	if err != nil {
		return nil, err
	}
	country, err := ParseCountryCode(r.CountryCode)
	if err != nil {
		return nil, err
	}
	return NewForeignBirthPlace(code, r.Name, country, from, to)
}

// LoadDataset reads and parses a dataset file.
func LoadDataset(path string) (*Dataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseDataset(data)
}

// Save writes the dataset to path atomically: it writes a temporary file in
// the same directory, then renames it over path, so a reader never sees a
// half-written file and a failed save leaves the previous file in place.
func (d *Dataset) Save(path string) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(d.MarshalDataset()); err != nil {
		return err
	}
	if err = tmp.Chmod(0o644); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
