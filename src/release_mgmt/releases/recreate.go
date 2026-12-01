// gitclt
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/release_mgmt/releases/recreate.go
// Original timestamp : 2026.12.01 00:31:34

package releases

import (
	"path/filepath"

	cerr "github.com/jeanfrancoisgratton/customError/v3"
	gol "github.com/jeanfrancoisgratton/gitoperationslib"
)

// RecreateRelease : this is a workaround needed because both Forgejo and GitHub APIs wouldn't allow adding assets
// in an existing release. To work around that limitation, we :
// 1) download all assets of the specified release
// 2) delete the release
// 3) re-create it and add the new assets to it
func RecreateRelease(repo, tag string, files []string) *cerr.CustomError {
	AllAssets, AssumeYes, CreateRelease = true, true, true
	var assets []gol.Asset
	var e *cerr.CustomError

	// 1. download existing assets off the specified tag/release
	if assets, e = DownloadAsset(repo, tag, nil); e != nil {
		return &cerr.CustomError{Title: "Could not download existing assets", Message: e.Error()}
	}

	// 2. delete the release and its assets
	if e = DeleteReleases(repo, []string{tag}); e != nil {
		return e
	}

	// 3a. Assemble a list of assets that were downloaded, including the TEMPDIR (if any) part of the path
	var toUpload []string
	for _, asset := range assets {
		toUpload = append(toUpload, filepath.Join(OutputTempDir, asset.Name))
	}
	for _, fn := range files {
		toUpload = append(toUpload, fn)
	}

	// 3b. Create the new release, upload all files from the old release, and the new files passed here in params
	if e = UploadAssets(repo, tag, toUpload); e != nil {
		return e
	}

	return nil
}
