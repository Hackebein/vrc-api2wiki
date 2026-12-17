package mediawiki

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type clientReleaseTransport func(*http.Request) (*http.Response, error)

func (transport clientReleaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestSyncIOSReleasePublishesFullVersionWithoutExactBuild(t *testing.T) {
	t.Parallel()
	const title = "Template:ClientBuild/ios"
	var edits []string
	client := &http.Client{Transport: clientReleaseTransport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.String() {
		case "https://itunes.apple.com/lookup?id=6448578770&country=us",
			"https://itunes.apple.com/lookup?id=6448578770&country=de":
			body = `{"results":[{"trackId":6448578770,"bundleId":"com.vrchat.mobile","version":"2026.4.2p3m3","releaseNotes":"https://docs.vrchat.com/docs/vrchat-202642p3"}]}`
		case "https://docs.vrchat.com/llms.txt":
			body = "- [VRChat 2026.4.2p3](https://docs.vrchat.com/docs/vrchat-202642p3.md): December 11 - Build 1956 - Live\n"
		case "https://wiki.example.test/api.php":
			switch req.FormValue("action") {
			case "query":
				body = `{"query":{"pages":{"1":{"revisions":[{"slots":{"main":{"*":"{{#switch:{{{1|display}}}\n |version = 2026.4.2p1\n |buildNumber = 1954\n}}"}}}]}}}}`
			case "edit":
				if got := req.FormValue("title"); got != title {
					t.Errorf("edited %q, want %q", got, title)
				}
				edits = append(edits, req.FormValue("text"))
				body = `{"edit":{"result":"Success"}}`
			default:
				t.Fatalf("unexpected wiki action %q", req.FormValue("action"))
			}
		default:
			t.Fatalf("unexpected request %s", req.URL)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"text/plain"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})}
	wiki := &MediaWikiClient{apiURL: "https://wiki.example.test/api.php", httpClient: client, tokens: map[string]string{"csrf": "test"}}

	if err := syncIOSRelease(wiki, t.TempDir(), client, nil); err != nil {
		t.Fatal(err)
	}
	if len(edits) != 1 {
		t.Fatalf("got %d edits, want one", len(edits))
	}
	for _, field := range []string{
		"|version = 2026.4.2p3m3\n",
		"|buildNumber = \n",
		"|display = 2026.4.2p3m3\n",
		"|releaseNotes = https://apps.apple.com/us/app/vrchat/id6448578770\n",
	} {
		if !strings.Contains(edits[0], field) {
			t.Errorf("wiki edit is missing %q in %q", field, edits[0])
		}
	}
}
