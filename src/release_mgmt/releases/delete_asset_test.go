// gitclt
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: src/release_mgmt/releases/delete_asset_test.go
// Original timestamp : 2026.12.02 06:53:11

package releases

import (
	"gitclt/testutil"
	"slices"
	"strings"
	"testing"

	cerr "github.com/jeanfrancoisgratton/customError/v3"
)

func TestDeleteAssets(t *testing.T) {
	defaults(t)
	s := &forgeState{}
	releaseServer(t, s)
	s.releases = []*fakeRelease{{id: 1, tag: "v1.0.0", assets: []fakeAsset{{id: 7, name: "a.rpm"}, {id: 8, name: "b.deb"}, {id: 9, name: "c.apk"}}}}

	var err *cerr.CustomError
	out := testutil.Run(t, func() { err = DeleteAssets("web", "v1.0.0", []string{"a.rpm"}) }, "")
	if err != nil || !strings.Contains(out, "Aborted") || len(s.deletes) != 0 {
		t.Fatalf("%v, deleted %v:\n%s", err, s.deletes, out)
	}

	testutil.Set(t, &AssumeYes, true)
	if err = DeleteAssets("web", "v1.0.0", []string{"a.rpm", "nope.rpm"}); err == nil || err.Title != "No such asset" || len(s.deletes) != 0 {
		t.Fatalf("unknown asset: %+v, deleted %v", err, s.deletes)
	}
	if err = DeleteAssets("web", "v2.0.0", []string{"a.rpm"}); err == nil || err.Title != "No such release" {
		t.Fatalf("no release: %+v", err)
	}

	out = testutil.Run(t, func() { err = DeleteAssets("web", "v1.0.0", []string{"c.apk", "a.rpm"}) })
	if err != nil || !slices.Equal(s.deletes, []string{"c.apk", "a.rpm"}) || !strings.Contains(out, "Deleted asset a.rpm") {
		t.Fatalf("%v, deleted %v:\n%s", err, s.deletes, out)
	}
	if got := assetNames(s.releases[0]); !slices.Equal(got, []string{"b.deb"}) {
		t.Fatalf("assets %v", got)
	}
}
