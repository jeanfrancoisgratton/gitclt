// gitclt
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/release_mgmt/releases/delete.go
// Original timestamp : 2026.10.29 19:10:00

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

// DeleteReleases deletes the releases of owner/repo's tags, drafts included; the tags themselves stay
// Every tag is checked before asking; the first failure stops the run, and the releases before it stay deleted
func DeleteReleases(repo string, tags []string) *cerr.CustomError {
	ctx := context.Background()
	c, owner, repo, ce := connect(ctx, repo)
	if ce != nil {
		return ce
	}
	if ce = checkRepo(ctx, c, owner, repo); ce != nil {
		return ce
	}
	tags = unique(tags)

	// One listing finds every release, drafts included (GetByTag does not see them)
	all, e := shared.FetchAll(ctx, func(ctx context.Context, o gol.ListOptions) (gol.Page[gol.Release], error) {
		return c.Releases().List(ctx, owner, repo, o)
	})
	if e != nil {
		return forge.Error(fmt.Sprintf("Unable to list the releases of %s/%s", owner, repo), e)
	}
	byTag := map[string]gol.Release{}
	for _, r := range all {
		byTag[r.TagName] = r
	}
	var missing []string
	for _, tag := range tags {
		if _, ok := byTag[tag]; !ok {
			missing = append(missing, tag)
		}
	}
	if len(missing) > 0 {
		return &cerr.CustomError{Title: "No such release", Code: http.StatusNotFound,
			Message: fmt.Sprintf("%s/%s has no release for %s", owner, repo, strings.Join(missing, ", "))}
	}

	if !confirm(fmt.Sprintf("Delete the release(s) of %s in %s/%s, with their assets (the tags stay) ? [y/N]: ", strings.Join(tags, ", "), owner, repo)) {
		fmt.Println("Aborted, no release is deleted")
		return nil
	}

	for _, tag := range tags {
		if e = c.Releases().Delete(ctx, owner, repo, byTag[tag].ID); e != nil {
			return forge.Error("Unable to delete the release of tag "+tag, e)
		}
		if !shared.QuietOutput {
			fmt.Println(hftx.EnabledSign("Deleted release " + hftx.Brown(tag)))
		}
	}
	return nil
}
