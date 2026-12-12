package mirror

import (
	"context"
	"fmt"
	"os"
)

// Install probes and verifies the archive before invoking importArchive exactly once.
// A canceled WSL import may continue server-side, so its input is preserved and reported.
func (d *Downloader) Install(ctx context.Context, config Config, tempParent string, importArchive func(context.Context, string) error, result func(Result), progress func(Progress)) error {
	if err := config.Validate(); err != nil {
		return err
	}
	if progress != nil {
		progress(Progress{Phase: "probing"})
	}
	results := d.Probe(ctx, config.Sources, result)
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(Rank(results)) == 0 {
		return fmt.Errorf("no reachable mirror; check probe results")
	}
	dir, err := os.MkdirTemp(tempParent, "lite-wsl-rootfs-")
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(dir)
		}
	}()
	// Keep the measured transfer figures so the finished task still reports real bytes.
	var last Progress
	measured := func(p Progress) {
		if p.Done > 0 || p.Total > 0 {
			last.Done, last.Total = p.Done, p.Total
			if p.Source != "" {
				last.Source = p.Source
			}
		}
		if progress != nil {
			progress(p)
		}
	}
	archive, err := d.Download(ctx, results, config.SHA256, dir, measured)
	if err != nil {
		return err
	}
	if progress != nil {
		progress(Progress{Phase: "importing"})
	}
	if err := importArchive(ctx, archive); err != nil {
		if ctx.Err() != nil {
			cleanup = false
			return fmt.Errorf("client canceled; WSL import may continue; archive retained at %s: %w", archive, ctx.Err())
		}
		return fmt.Errorf("import failed; not retrying another source; inspect the target directory and WSL registration: %w", err)
	}
	if progress != nil {
		last.Phase = "done"
		progress(last)
	}
	return nil
}
