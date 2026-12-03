// gitclt
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/release_mgmt/releases/helpers.go
// Original timestamp : 2026.11.30 18:51:25

package releases

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	cerr "github.com/jeanfrancoisgratton/customError/v3"
	gol "github.com/jeanfrancoisgratton/gitoperationslib"
	hf "github.com/jeanfrancoisgratton/helperFunctions/v5"
	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
)

// Deletion cannot be undone; ask unless --yes was passed
func confirm(question string) bool {
	if AssumeYes {
		return true
	}
	a := strings.ToLower(strings.TrimSpace(hf.GetStringValFromPrompt(hftx.WarningSign(question))))
	return a == "y" || a == "yes"
}

// unique drops repeated arguments, keeping the first occurrence's order
func unique(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}

// saveAssetToFile streams a single release asset to a local binary file and closes handles immediately upon completion.
func saveAssetToFile(ctx context.Context, rels gol.Releases, owner, repo, tag, assetName string) *cerr.CustomError {
	rc, err := rels.DownloadAssetByName(ctx, owner, repo, tag, assetName)
	switch {
	case errors.Is(err, gol.ErrAssetNotFound):
		return &cerr.CustomError{Title: "Unable to download asset", Message: "Asset " + hftx.Gold(assetName) + " not found"}
	case errors.Is(err, gol.ErrAmbiguousAsset):
		return &cerr.CustomError{Title: "Unable to download asset", Message: "Ambiguous asset " + hftx.Gold(assetName)}
	case gol.IsNotFound(err):
		return &cerr.CustomError{Title: "Unable to download asset", Message: "Asset " + hftx.Gold(assetName) + " not found"}
	case err != nil:
		return &cerr.CustomError{Title: "Unable to download asset", Message: err.Error()}
	}
	defer rc.Close()

	outFile, err := os.Create(filepath.Join(OutputTempDir, assetName))
	if err != nil {
		return &cerr.CustomError{
			Title:   "Unable to create file",
			Message: fmt.Sprintf("could not create %s: %v", hftx.Gold(assetName), err),
		}
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, rc); err != nil {
		return &cerr.CustomError{
			Title:   "Unable to write file",
			Message: fmt.Sprintf("error writing %s: %v", hftx.Gold(assetName), err),
		}
	}

	return nil
}

// ensureWritableDir verifies that dir exists (creating it if needed) and is writable by the current user.
// this will mainly be used when downloading assets
func ensureWritableDir(dir string) *cerr.CustomError {
	// 1. Create directory if it doesn't exist (no-op if it already exists)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return &cerr.CustomError{
			Title:   "Invalid output directory",
			Message: fmt.Sprintf("unable to create directory %s: %v", hftx.Gold(dir), err),
		}
	}

	// 2. Verify write permissions by creating and deleting a temporary probe file
	tmpFile, err := os.CreateTemp(dir, ".writecheck-*")
	if err != nil {
		return &cerr.CustomError{
			Title:   "Permission denied",
			Message: fmt.Sprintf("directory %s is not writable: %v", hftx.Gold(dir), err),
		}
	}
	tmpName := tmpFile.Name()
	tmpFile.Close()
	os.Remove(tmpName)

	return nil
}
