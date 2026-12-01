// gitclt
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/release_mgmt/releases/download.go
// Original timestamp : 2026.11.11 00:51:09

package releases

import (
	"context"
	"fmt"

	cerr "github.com/jeanfrancoisgratton/customError/v3"
	gol "github.com/jeanfrancoisgratton/gitoperationslib"
	hffsfx "github.com/jeanfrancoisgratton/helperFunctions/v5/filesystemfx"
	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
)

// DownloadAsset : the name says it all... :-)
// Allows downloading assets (that is, anything but the source code archives) off a repo:tag combo

func DownloadAsset(repo, tag string, assets []string) ([]gol.Asset, *cerr.CustomError) {
	var repoassets []gol.Asset
	var ce *cerr.CustomError
	ctx := context.Background()

	c, owner, repo, ce := connect(ctx, repo)
	if ce != nil {
		return nil, ce
	}

	// Checked first: a missing <REPO> or <TAG> shifts the files into their place, and the 404 would otherwise
	// look like a release lookup failure
	if ce = checkRepo(ctx, c, owner, repo); ce != nil {
		if ce.Title == "No such repository" {
			ce.Message += "(usage: gitclt release download-asset [<REPO>] <TAG> <FILE>...; to download several files to the current clone's repository: . <TAG> <FILE>...)"
		}
		return nil, ce
	}
	if OutputTempDir != "" && OutputTempDir != "." { // or default OutputDir to "."
		if e := hffsfx.EnsureWritableDir(OutputTempDir); e != nil {
			return nil, &cerr.CustomError{Title: "Could not write files in " + OutputTempDir, Message: e.Error()}
		}
	}

	// Fetch all assets from the release
	if repoassets, ce = ListAssets(repo, tag, false); ce != nil {
		return nil, ce
	}

	// Index available repo assets by name for O(1) lookup
	availableAssets := make(map[string]gol.Asset, len(repoassets))
	for _, ra := range repoassets {
		availableAssets[ra.Name] = ra
	}

	// Determine the final list of gol.Asset objects to download
	var toDownload []gol.Asset
	if AllAssets {
		toDownload = repoassets
	} else {
		toDownload = make([]gol.Asset, 0, len(assets))
		for _, requestedName := range assets {
			asset, exists := availableAssets[requestedName]
			if !exists {
				return nil, &cerr.CustomError{
					Title:   "Asset not found",
					Message: fmt.Sprintf("asset %q does not exist in release %q", hftx.Gold(requestedName), hftx.Gold(tag)),
				}
			}
			toDownload = append(toDownload, asset)
		}
	}

	// Download each validated asset
	rels := c.Releases()
	for _, asset := range toDownload {
		if ce := saveAssetToFile(ctx, rels, OwnerOrg, repo, tag, asset.Name); ce != nil {
			return nil, ce
		}
	}

	return toDownload, nil
}
