package vrchat

import (
	"fmt"
	"net/http"
	"testing"
)

func TestFetchAppStoreReleaseWithMobileRevision(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		us   string
		de   string
		want string
	}{
		{"reported update", "2026.4.2p3m2", "2026.4.2p3m3", "2026.4.2p3m3"},
		{"numeric ordering", "2026.4.2p3m10", "2026.4.2p3m9", "2026.4.2p3m10"},
		{"same patch without revision", "2026.4.2p3", "2026.4.2p3m1", "2026.4.2p3m1"},
		{"new patch with no mobile suffix", "2026.4.2p2m10", "2026.4.2p3", "2026.4.2p3"},
		{"historical hyphen revision", "2026.3.2p2-1", "2026.3.2p2-2", "2026.3.2p2-2"},
		{"revision without a patch", "2026.4.2m3", "2026.4.2p1", "2026.4.2p1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: releaseTestTransport(func(req *http.Request) (*http.Response, error) {
				version := tt.us
				if req.URL.Query().Get("country") == "de" {
					version = tt.de
				}
				body := fmt.Sprintf(`{"results":[{"trackId":6448578770,"bundleId":"com.vrchat.mobile","version":%q}]}`, version)
				return releaseResponse(req, http.StatusOK, body), nil
			})}
			listing, err := FetchAppStoreRelease(client)
			if err != nil {
				t.Fatal(err)
			}
			if listing.Version != tt.want {
				t.Errorf("selected version %q, want %q", listing.Version, tt.want)
			}
		})
	}
}
