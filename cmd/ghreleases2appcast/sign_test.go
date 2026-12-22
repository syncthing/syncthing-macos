package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/github"
)

// Vector from Sparkle 2.11.0: `sign_update --ed-key-file key.txt -p data`.
const (
	testPrivateKey = "AQIDBAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyA="
	testPublicKey  = "ebVWLo/mVPlAeLES6KmLp5AfhTrmlb7X4OORC60ElmQ="
	testSignature  = "K5fL58JQ6FTSxdWxK64vWMN8IzyUyx5Jf0ZFZyXX1DtZxquXJKdN2VJ2JzZTXEVREmNHcwisYJJC+lA4CI5iBA=="
)

func TestSparkleSignMatchesSignUpdate(t *testing.T) {
	sig, err := sparkleSign([]byte("syncthing-macos"), testPrivateKey+"\n", testPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if sig != testSignature {
		t.Fatalf("got %s, want %s", sig, testSignature)
	}
}

func TestSparkleSignRejectsWrongPublicKey(t *testing.T) {
	if _, err := sparkleSign(nil, testPrivateKey, "AAAA"); err == nil {
		t.Fatal("signed with a key that does not match SUPublicEDKey")
	}
}

func TestSparkleSignRejectsBadPrivateKey(t *testing.T) {
	for _, key := range []string{"not base64!", "AAAA"} {
		if _, err := sparkleSign(nil, key, testPublicKey); err == nil {
			t.Fatalf("accepted private key %q", key)
		}
	}
}

func TestReleaseItemReadsEdSignature(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, testSignature)
	}))
	defer srv.Close()

	name := func(s string) *string { return &s }
	size := 1234
	release := &github.RepositoryRelease{
		TagName:     name("v2.3.0-1"),
		PublishedAt: &github.Timestamp{},
		Assets: []github.ReleaseAsset{
			{Name: name("Syncthing-2.3.0-1.dmg"), BrowserDownloadURL: name("https://example.invalid/Syncthing-2.3.0-1.dmg"), Size: &size},
			{Name: name("Syncthing-2.3.0-1.dmg.edsig"), BrowserDownloadURL: name(srv.URL)},
		},
	}
	item, err := githubRepositoryReleaseToSparkleItem(release)
	if err != nil {
		t.Fatal(err)
	}
	if e := item.Enclosure; e.EdSignature != testSignature || e.Length != size || e.URL != "https://example.invalid/Syncthing-2.3.0-1.dmg" {
		t.Fatalf("unexpected enclosure %+v", e)
	}
}
