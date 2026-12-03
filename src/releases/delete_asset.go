// gitclt
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/release_mgmt/releases/delete_asset.go
// Original timestamp : 2026.12.02 06:51:40

package releases

import (
	"context"
	"fmt"
	"gitclt/forge"
	"gitclt/shared"
	"net/http"
	"strings"

	cerr "github.com/jeanfrancoisgratton/customError/v3"
	gol "github.com/jeanfrancoisgratton/gitoperationslib"
	hftx "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
)

// DeleteAssets deletes files attached to the release of owner/repo's tag
// Every name is checked before asking; the first failure stops the run, and the assets before it stay deleted
func DeleteAssets(repo, tag string, names []string) *cerr.CustomError {
	ctx := context.Background()
	c, owner, repo, ce := connect(ctx, repo)
	if ce != nil {
		return ce
	}
	if ce = checkRepo(ctx, c, owner, repo); ce != nil {
		return ce
	}
	names = unique(names)

	rel, ce := findRelease(ctx, c, owner, repo, tag)
	if ce != nil {
		return ce
	}
	if rel == nil {
		return &cerr.CustomError{Title: "No such release", Code: http.StatusNotFound,
			Message: fmt.Sprintf("%s/%s has no release for tag %s", owner, repo, tag)}
	}
	assets, e := shared.FetchAll(ctx, func(ctx context.Context, o gol.ListOptions) (gol.Page[gol.Asset], error) {
		return c.Releases().ListAssets(ctx, owner, repo, rel.ID, o)
	})
	if e != nil {
		return forge.Error("Unable to list the assets of release "+tag, e)
	}
	byName := map[string]gol.Asset{}
	for _, a := range assets {
		byName[a.Name] = a
	}
	var missing []string
	for _, name := range names {
		if _, ok := byName[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return &cerr.CustomError{Title: "No such asset", Code: http.StatusNotFound,
			Message: fmt.Sprintf("release %s has no %s", tag, strings.Join(missing, ", "))}
	}

	if !confirm(fmt.Sprintf("Delete %s from release %s of %s/%s ? [y/N]: ", strings.Join(names, ", "), tag, owner, repo)) {
		fmt.Println("Aborted, no asset is deleted")
		return nil
	}

	for _, name := range names {
		if e = c.Releases().DeleteAsset(ctx, owner, repo, rel.ID, byName[name].ID); e != nil {
			return forge.Error("Unable to delete the asset "+name, e)
		}
		if !shared.QuietOutput {
			fmt.Println(hftx.EnabledSign("Deleted asset " + hftx.Brown(name)))
		}
	}
	return nil
}
