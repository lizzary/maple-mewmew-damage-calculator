package update

import (
	"context"
	"os"
	"path/filepath"
)

// Install prepares an entire release before handing it to an independent
// installer. The server can shut down as soon as Install returns successfully.
func (r Release) Install(ctx context.Context, executable string) error {
	dir, err := os.MkdirTemp("", "maple-update-*")
	if err != nil {
		return err
	}
	handedOff := false
	defer func() {
		if !handedOff {
			os.RemoveAll(dir)
		}
	}()
	archive, err := r.Download(ctx, dir)
	if err != nil {
		return err
	}
	payload, err := StageArchive(ctx, archive, dir, filepath.Base(executable))
	if err != nil {
		return err
	}
	if err := StartInstaller(ctx, dir, payload, executable); err != nil {
		return err
	}
	handedOff = true
	return nil
}
