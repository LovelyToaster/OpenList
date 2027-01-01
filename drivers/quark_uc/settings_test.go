package quark

import (
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	"testing"
)

func TestDownloadSettings(t *testing.T) {
	for _, c := range []struct {
		name               string
		n, p, wantN, wantP int
	}{
		{"Quark", 0, 0, 6, 4}, {"Quark", 16, 1, 16, 1}, {"Quark", 3, 10, 3, 10}, {"Quark", 17, -1, 6, 4}, {"UC", 0, 0, 6, 4}, {"UC", 8, 4, 8, 4},
	} {
		var d QuarkOrUC
		d.config.Name = c.name
		d.DownloadConcurrency, d.DownloadPartMB = c.n, c.p
		if n, p := d.downloadSettings(); n != c.wantN || p != c.wantP*utils.MB {
			t.Fatalf("%+v got %d %d", c, n, p)
		}
	}
}
