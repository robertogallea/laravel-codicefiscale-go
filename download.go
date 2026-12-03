package laravelcf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"go.laravel.com/httpclient"
)

// attempts is the PHP package's retry policy (DownloadRetryPolicy): three
// attempts, a pause between them, and only for a failure a retry can fix: a
// dropped connection, a server error, or an ISTAT page cut short. A client
// error (4xx) fails at once. The loop is ours rather than the client's Retry
// because that one cannot see a response whose body was cut short after a 200.
const attempts = 3

const (
	// istatPageSize is ISTAT's page size, as in PHP. The report is fetched in
	// pages because the public endpoint cuts a large one short.
	istatPageSize = 200
	// maxIstatPages guards against a changed API sending the fetch round in
	// circles.
	maxIstatPages = 200
)

// incompletePageError is an ISTAT response that is not a complete JSON page.
type incompletePageError struct{ message string }

func (e *incompletePageError) Error() string { return e.message }

func isTransient(err error) bool {
	if _, ok := errors.AsType[*httpclient.ConnectionError](err); ok {
		return true
	}
	if _, ok := errors.AsType[*incompletePageError](err); ok {
		return true
	}
	if status, ok := errors.AsType[*httpclient.StatusError](err); ok {
		return status.Response.ServerError()
	}
	return false
}

// retrying runs attempt up to [attempts] times, pausing between them, while it
// fails with something a retry can fix.
func retrying[T any](ctx context.Context, delay time.Duration, attempt func() (T, error)) (T, error) {
	for number := 1; ; number++ {
		value, err := attempt()
		if err == nil || !isTransient(err) || number >= attempts || ctx.Err() != nil {
			return value, err
		}
		if delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return value, err
			}
		}
	}
}

// downloader fetches the sources with the framework's HTTP client.
type downloader struct {
	delay time.Duration
}

func (d downloader) bytes(ctx context.Context, sourceURL string) ([]byte, error) {
	return retrying(ctx, d.delay, func() ([]byte, error) {
		res, err := httpclient.EnsureSuccessful().Get(ctx, sourceURL)
		if err != nil {
			return nil, err
		}
		return res.Body, nil
	})
}

// istatPage is one page of ISTAT's paged report.
type istatPage struct {
	total int
	rows  []json.RawMessage
}

// istatPages fetches ISTAT's paged report, as pages of the
// {"resultset": [...]} document the core parses.
//
// Each page is retried on its own. The fetch fails unless it collects exactly
// the number of rows the report declares in totalRows, so a short report is
// never accepted.
func (d downloader) istatPages(ctx context.Context, baseURL string) ([][]byte, error) {
	first, err := d.istatPage(ctx, baseURL, 1)
	if err != nil {
		return nil, err
	}
	pages := max(1, (first.total+istatPageSize-1)/istatPageSize)
	if pages > maxIstatPages {
		return nil, fmt.Errorf("the ISTAT report at %q declares %d rows, more than %d pages of %d", baseURL, first.total, maxIstatPages, istatPageSize)
	}

	collected := len(first.rows)
	out := [][]byte{first.encoded()}
	for number := 2; number <= pages; number++ {
		page, err := d.istatPage(ctx, baseURL, number)
		if err != nil {
			return nil, err
		}
		collected += len(page.rows)
		out = append(out, page.encoded())
	}
	if collected != first.total {
		return nil, fmt.Errorf("the ISTAT report at %q collected %d of %d rows", baseURL, collected, first.total)
	}
	return out, nil
}

func (p istatPage) encoded() []byte {
	var b bytes.Buffer
	b.WriteString(`{"resultset":[`)
	for i, row := range p.rows {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(row)
	}
	b.WriteString(`]}`)
	return b.Bytes()
}

func (d downloader) istatPage(ctx context.Context, baseURL string, number int) (istatPage, error) {
	pageURL := fmt.Sprintf("%s?%s", baseURL, url.Values{
		"PageNum":  {fmt.Sprint(number)},
		"PageSize": {fmt.Sprint(istatPageSize)},
	}.Encode())
	return retrying(ctx, d.delay, func() (istatPage, error) {
		// The endpoint answers 400 to an empty JSON array and 411 to no body.
		res, err := httpclient.Body([]byte("{}"), "application/json").EnsureSuccessful().Post(ctx, pageURL)
		if err != nil {
			return istatPage{}, err
		}
		incomplete := &incompletePageError{fmt.Sprintf("the ISTAT report page %q is not a complete JSON page", pageURL)}
		var page struct {
			TotalRows *int               `json:"totalRows"`
			Body      *[]json.RawMessage `json:"body"`
		}
		if json.Unmarshal(res.Body, &page) != nil || page.TotalRows == nil || page.Body == nil {
			return istatPage{}, incomplete
		}
		return istatPage{total: *page.TotalRows, rows: *page.Body}, nil
	})
}
