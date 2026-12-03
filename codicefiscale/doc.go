// Package codicefiscale parses, validates and generates Italian codici
// fiscali with the same rules as the PHP package
// robertogallea/laravel-codicefiscale 3.x.
//
// The package has no dependency outside the standard library, never reads a
// clock and never does network I/O. The core has no clock, so [Parser],
// [Validator] and [Matcher] take an explicit reference date
// ([WithReferenceDate]).
//
// The README, https://github.com/robertogallea/laravel-codicefiscale-go/blob/main/codicefiscale/README.md,
// walks through parsing, validating, generating, matching, omocodia, building
// a birthplace dataset and storage, with examples that go test checks. Domain
// terms are defined in CONTEXT.md at the repository root. The subpackage
// sources builds a dataset from the downloaded files, and faker makes fake
// codici fiscali.
package codicefiscale
