package codicefiscale

import (
	"iter"
	"slices"
	"sort"
	"strings"
)

// SearchOptions narrows a BirthPlaceRepository.Search.
type SearchOptions struct {
	// On, if set, keeps only records valid on that date.
	On *Date
	// Limit, if set, caps the number of records yielded; a limit of zero
	// yields none.
	Limit *int
}

// A BirthPlaceRepository is a source of BirthPlace records. Its methods are
// synchronous and take no context.Context, because a lookup never does I/O
// (ADR-0010). An implementation must be safe for concurrent use.
//
// Only Eras, Find and Search are implemented: attributability is computed
// once from the eras by AttributableEra and IsAttributable, never by an
// implementation (ADR-0003).
type BirthPlaceRepository interface {
	// Eras returns every era of code, oldest first (ascending ValidFrom);
	// empty for a code that never existed.
	Eras(code BirthPlaceCode) []BirthPlace

	// Find returns the era of code valid on the given date, if any. The date
	// is required: the core never reads a clock.
	Find(code BirthPlaceCode, on Date) (BirthPlace, bool)

	// Search yields the records whose name contains name, matched
	// case- and accent-insensitively on NormalizePlaceName. They come in
	// this order: open-ended eras first, then later ValidTo, then later
	// ValidFrom.
	Search(name string, opts SearchOptions) iter.Seq[BirthPlace]
}

// SelectAttributableEra returns the attributable era among eras for a birth
// date (ADR-0003): the era valid on that date, otherwise the earliest era
// instituted after it. ok is false when every era ended on or before the birth
// date, or eras is empty. eras may come in any order.
func SelectAttributableEra(eras []BirthPlace, birthDate Date) (era BirthPlace, ok bool) {
	for _, e := range eras {
		if to, closed := e.ValidTo(); closed && !to.After(birthDate) {
			continue
		}
		if !ok || e.ValidFrom().Before(era.ValidFrom()) {
			era, ok = e, true
		}
	}
	return era, ok
}

// AttributableEra returns the attributable era of code for birthDate in repo.
func AttributableEra(repo BirthPlaceRepository, code BirthPlaceCode, birthDate Date) (BirthPlace, bool) {
	return SelectAttributableEra(repo.Eras(code), birthDate)
}

// IsAttributable reports whether code is attributable for birthDate in repo
// (ADR-0003): at least one era was valid on it or on a later date.
func IsAttributable(repo BirthPlaceRepository, code BirthPlaceCode, birthDate Date) bool {
	_, ok := AttributableEra(repo, code, birthDate)
	return ok
}

// InMemoryBirthPlaceRepository is a BirthPlaceRepository holding every record
// in memory. It is immutable once built, so it is safe for concurrent use.
type InMemoryBirthPlaceRepository struct {
	records []entry
	byCode  map[BirthPlaceCode][]int
}

type entry struct {
	place BirthPlace
	name  string
}

// NewInMemoryBirthPlaceRepository builds a repository from places, copying
// the slice. Insertion order breaks ties in Search ordering.
func NewInMemoryBirthPlaceRepository(places []BirthPlace) *InMemoryBirthPlaceRepository {
	r := &InMemoryBirthPlaceRepository{
		records: make([]entry, 0, len(places)),
		byCode:  make(map[BirthPlaceCode][]int),
	}
	for _, p := range places {
		r.byCode[p.Code()] = append(r.byCode[p.Code()], len(r.records))
		r.records = append(r.records, entry{place: p, name: NormalizePlaceName(p.Name())})
	}
	return r
}

// Len is the number of records (eras) held.
func (r *InMemoryBirthPlaceRepository) Len() int { return len(r.records) }

// Eras implements BirthPlaceRepository.
func (r *InMemoryBirthPlaceRepository) Eras(code BirthPlaceCode) []BirthPlace {
	idx := r.byCode[code]
	eras := make([]BirthPlace, len(idx))
	for i, j := range idx {
		eras[i] = r.records[j].place
	}
	sort.SliceStable(eras, func(a, b int) bool { return eras[a].ValidFrom().Before(eras[b].ValidFrom()) })
	return eras
}

// Find implements BirthPlaceRepository.
func (r *InMemoryBirthPlaceRepository) Find(code BirthPlaceCode, on Date) (BirthPlace, bool) {
	for _, j := range r.byCode[code] {
		if p := r.records[j].place; p.WasValidOn(on) {
			return p, true
		}
	}
	return nil, false
}

// mostRecentFirst orders open-ended first, then later ValidTo, then later
// ValidFrom.
func mostRecentFirst(a, b BirthPlace) int {
	aTo, aClosed := a.ValidTo()
	bTo, bClosed := b.ValidTo()
	switch {
	case !aClosed && bClosed:
		return -1
	case aClosed && !bClosed:
		return 1
	case aClosed && bClosed && aTo != bTo:
		return bTo.Compare(aTo)
	}
	return b.ValidFrom().Compare(a.ValidFrom())
}

// Search implements BirthPlaceRepository.
func (r *InMemoryBirthPlaceRepository) Search(name string, opts SearchOptions) iter.Seq[BirthPlace] {
	needle := NormalizePlaceName(name)
	var matches []BirthPlace
	for _, e := range r.records {
		if opts.On != nil && !e.place.WasValidOn(*opts.On) {
			continue
		}
		if strings.Contains(e.name, needle) {
			matches = append(matches, e.place)
		}
	}
	slices.SortStableFunc(matches, mostRecentFirst)
	return func(yield func(BirthPlace) bool) {
		for i, p := range matches {
			if opts.Limit != nil && i >= *opts.Limit {
				return
			}
			if !yield(p) {
				return
			}
		}
	}
}
