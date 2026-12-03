package laravelcf

import (
	"context"
	"os"
	"path/filepath"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale/sources"
)

// UpdatePlaces is the codice-fiscale:update-places command: it downloads every
// source, rebuilds the birthplace dataset and writes it atomically. A failure
// at any step leaves the previous dataset file untouched.
//
// The package registers it but never schedules it. To refresh the data
// weekly, schedule it in the application; see the README.
type UpdatePlaces struct{}

// Name implements [laravel.Command].
func (*UpdatePlaces) Name() string { return "codice-fiscale:update-places" }

// Description implements [laravel.Command].
func (*UpdatePlaces) Description() string {
	return "Download the birthplace sources and rebuild the birthplace dataset"
}

// Run implements [laravel.Command].
func (*UpdatePlaces) Run(ctx context.Context, c *console.Console) error {
	p := From(ctx)
	cfg := p.cfg
	dl := downloader{delay: cfg.RetryDelay}

	c.Info("Downloading ANPR comuni archive...")
	anpr, err := dl.bytes(ctx, cfg.Sources.Municipalities)
	if err != nil {
		return err
	}
	c.Info("Downloading ISTAT suppressed-comuni report...")
	suppressed, err := dl.istatPages(ctx, cfg.Sources.SuppressedMunicipalities)
	if err != nil {
		return err
	}
	c.Info("Downloading MAECI stati-esteri table...")
	maeci, err := dl.bytes(ctx, cfg.Sources.Countries)
	if err != nil {
		return err
	}
	c.Info("Downloading ISTAT historical foreign-countries report...")
	historical, err := dl.bytes(ctx, cfg.Sources.HistoricalCountries)
	if err != nil {
		return err
	}

	today := codicefiscale.Date(date.Today(ctx))
	dataset, err := sources.BuildDataset(sources.SourceFiles{
		ANPRComuni:               sources.Download[[]byte]{Content: anpr, DownloadedOn: today},
		ISTATSuppressedComuni:    sources.Download[[][]byte]{Content: suppressed, DownloadedOn: today},
		MAECIStatiEsteri:         sources.Download[[]byte]{Content: maeci, DownloadedOn: today},
		ISTATHistoricalCountries: sources.Download[[]byte]{Content: historical, DownloadedOn: today},
	})
	if err != nil {
		return err
	}

	domestic, foreign := 0, 0
	for place := range dataset.Places() {
		if _, ok := place.(codicefiscale.DomesticBirthPlace); ok {
			domestic++
		} else {
			foreign++
		}
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DatasetPath), 0o755); err != nil {
		return err
	}
	if err := dataset.Save(cfg.DatasetPath); err != nil {
		return err
	}
	// Swap in this process's repository directly; other processes notice the
	// replaced file on their next reload check.
	p.swapInWritten(dataset.Repository())
	c.Linef("Wrote %d domestic and %d foreign birthplaces to %s.", domestic, foreign, cfg.DatasetPath)
	return nil
}
