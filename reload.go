package laravelcf

import (
	"context"
	"log/slog"
	"os"

	"github.com/robertogallea/laravel-codicefiscale-go/codicefiscale"
)

// ReloadTick is the name of the tick that reloads the dataset when its file
// is replaced. The package registers it unless CODICEFISCALE_RELOAD_INTERVAL
// is 0.
const ReloadTick = "codice-fiscale:reload-places"

// stampOf identifies one version of the dataset file: its device and inode (an
// atomic rename always changes them), modification time and length. It is nil
// when the file cannot be read.
func stampOf(path string) os.FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	return info
}

func sameStamp(a, b os.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return os.SameFile(a, b) && a.ModTime().Equal(b.ModTime()) && a.Size() == b.Size()
}

// swapInWritten swaps in a repository built from the file the caller has just
// written, and remembers the file's stamp so the next reload check leaves it
// be.
func (p *Package) swapInWritten(repo *codicefiscale.InMemoryBirthPlaceRepository) {
	p.seenMu.Lock()
	defer p.seenMu.Unlock()
	p.repo.Store(repo)
	p.seen = stampOf(p.cfg.DatasetPath)
}

// reloadIfChanged reloads the dataset file when it is not the version being
// served. A missing file, or one that cannot be loaded, leaves the current
// data in place; a bad file is warned about once, not at every check. The new
// repository is built before it is swapped in through the atomic pointer, so
// a lookup never waits.
func (p *Package) reloadIfChanged(ctx context.Context) error {
	path := p.cfg.DatasetPath
	stamp := stampOf(path)
	if stamp == nil {
		return nil
	}

	p.seenMu.Lock()
	defer p.seenMu.Unlock()
	if sameStamp(stamp, p.seen) {
		return nil
	}
	// Remember the stamp even when the file is bad, so it is warned about once
	// rather than at every check.
	p.seen = stamp
	dataset, err := codicefiscale.LoadDataset(path)
	if err != nil {
		slog.WarnContext(ctx, "the birthplace dataset file changed but cannot be loaded; keeping the current birthplace data",
			"path", path, "error", err)
		return nil
	}
	p.repo.Store(dataset.Repository())
	slog.InfoContext(ctx, "reloaded the birthplace dataset", "path", path)
	return nil
}
