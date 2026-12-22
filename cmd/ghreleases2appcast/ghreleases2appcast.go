// Github releases to Sparkle Framework appcast.xml converter
package main

import (
	"os"
	"bytes"
	"context"
	"encoding/xml"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"strconv"
	"strings"
	"time"
	"net/http"

	"golang.org/x/oauth2"
	"github.com/google/go-github/github"
	"github.com/hashicorp/go-version"
	"github.com/russross/blackfriday/v2"
)

var githubOrg string
var githubRepo string
var appcastURL string
var outFilename string
var withPrereleases bool
var signFile string
var infoPlist string

func init() {
	flag.BoolVar(&withPrereleases, "with-prereleases", false, "Enable appcasting prereleases")
	flag.StringVar(&outFilename, "o", "appcast.xml", "Output filename")
	flag.StringVar(&githubOrg, "github-org", "syncthing", "Organisation name on github")
	flag.StringVar(&githubRepo, "github-repo", "syncthing-macos", "Repository name on github")
	flag.StringVar(&appcastURL, "appcast-url", "https://upgrades.syncthing.net/syncthing-macos/appcast.xml", "Sparkle appcast.xml URL")
	flag.StringVar(&signFile, "sign", "", "Print the Sparkle EdDSA signature of this file, using the key in $SPARKLE_ED_PRIVATE_KEY, and exit")
	flag.StringVar(&infoPlist, "info-plist", "../../syncthing/Info.plist", "Info.plist whose SUPublicEDKey the signing key must match")
}

func getGHOAuth2ClientFromEnv() *http.Client {
	ghAPIKey := os.Getenv("GITHUB_API_KEY")
	if ghAPIKey == "" {
		return nil
	}

	log.Printf("Using github API key from envvar (GITHUB_API_KEY)")

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: ghAPIKey},
	)

	return oauth2.NewClient(ctx, ts)
}

func main() {
	flag.Parse()
	if signFile != "" {
		if err := printSignature(signFile, infoPlist); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Load github releases
	log.Printf("loading github releases from %s/%s", githubOrg, githubRepo)

	ghclient := github.NewClient(getGHOAuth2ClientFromEnv())
	releases, _, err := ghclient.Repositories.ListReleases(context.Background(), githubOrg, githubRepo, nil)
	if err != nil {
		log.Fatal(err)
	}

	// Collect Sparkle items
	var items SparkleItems

	for _, release := range releases {
		if *release.Prerelease && !withPrereleases {
			log.Println("skip prelease", *release.TagName)
			continue
		}

		item, err := githubRepositoryReleaseToSparkleItem(release)
		if err != nil {
			log.Println("warning:", err)
			continue
		}

		sparkleItemCheckCriticalUpdate(&item)

		log.Println("added release at", item.Enclosure.URL)
		items = append(items, item)
	}

	// Create the Sparkle appcast.xml
	s := &Sparkle{
		Version:      "2.0",
		XMLNSSparkle: "http://www.andymatuschak.org/xml-namespaces/sparkle",
		XMLNSDC:      "http://purl.org/dc/elements/1.1/",
		Channels: []SparkleChannel{
			SparkleChannel{
				Title:       "Syncthing for macOS",
				Link:        appcastURL,
				Description: "Most recent changes with links to updates.",
				Language:    "en",
				Items:       items,
			},
		},
	}

	// Write the XML to outFile
	xmlOut := bytes.NewBuffer(nil)
	xmlOut.Write([]byte(xml.Header))
	xw := xml.NewEncoder(xmlOut)
	xw.Indent("", "  ")
	xw.Encode(s)

	err = ioutil.WriteFile(outFilename, xmlOut.Bytes(), 0755)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("appcast file", outFilename, "successfully written")
	log.Println("appcast.xml url:", appcastURL)
}

func githubRepositoryReleaseToSparkleItem(release *github.RepositoryRelease) (SparkleItem, error) {
	// Decode git tag using semver spec
	rTag := release.GetTagName()
	rVersion, _ := version.NewVersion(rTag)
	rSegments := rVersion.Segments()
	if len(rSegments) != 3 {
		return SparkleItem{}, fmt.Errorf("git tag '%s' has no 3 semver segments", rTag)
	}

	// Make sure the tags starts with 'v'
	if rTag[0] != 'v' {
		return SparkleItem{}, fmt.Errorf("git tag '%s' doesn't start with a 'v'", rTag)
	}

	// Generate CFBundleVersion for Sparkle
	// "v0.14.48-1" ->  "144801"
	// "v1.0.0-2"   ->  "100000002" (new scheme, see issue #90)
	distVersion, err := strconv.ParseUint(rVersion.Prerelease(), 10, 8)
	if err != nil {
		return SparkleItem{}, fmt.Errorf("git tag '%s' semver prerelease '%s' is invalid: %v", rTag, rVersion.Prerelease(), err)
	}

	var sparkleVersion string

	// Versions after major 0 will use the new scheme (see issue #90)
	if rSegments[0] > 0 {
		sparkleVersion = fmt.Sprintf("%d%03d%03d%02d", rSegments[0], rSegments[1], rSegments[2], distVersion)
	} else {
		sparkleVersion = fmt.Sprintf("%02d%02d%02d", rSegments[1], rSegments[2], distVersion)
	}

	// Search for dmg in release assets
	var dmgAsset *github.ReleaseAsset

	for i, asset := range release.Assets {
		if strings.HasSuffix(asset.GetBrowserDownloadURL(), ".dmg") {
			dmgAsset = &release.Assets[i]
			break
		}
	}

	if dmgAsset == nil {
		return SparkleItem{}, fmt.Errorf("no dmg found for release %s", rTag)
	}

	// EdDSA signature uploaded next to the dmg by the release workflow (-sign).
	// Releases from before EdDSA signing have none.
	var edSignature string
	for _, asset := range release.Assets {
		if asset.GetName() != dmgAsset.GetName()+".edsig" {
			continue
		}
		sig, err := fetchText(asset.GetBrowserDownloadURL())
		if err != nil {
			// An unsigned item would be rejected by apps with SUPublicEDKey: keep the old appcast instead.
			log.Fatalf("release %s: fetch EdDSA signature: %v", rTag, err)
		}
		edSignature = sig
	}

	// Translate github Markdown description to HTML and add the item to the list
	htmlDescription := blackfriday.Run([]byte(release.GetBody()))

	item := SparkleItem{
		Title:       release.GetName(),
		PubDate:     release.PublishedAt.Format(time.RFC1123),
		Description: SparkleCdataString{Value: string(htmlDescription)},
		Enclosure: SparkleEnclosure{
			SparkleShortVersionString: rTag,
			SparkleVersion:            sparkleVersion,
			URL:                       dmgAsset.GetBrowserDownloadURL(),
			Type:                      "application/octet-stream",
			Length:                    dmgAsset.GetSize(),
			EdSignature:               edSignature,
		},
	}

	return item, nil
}

func fetchText(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := ioutil.ReadAll(resp.Body)
	return strings.TrimSpace(string(body)), err
}

func sparkleItemCheckCriticalUpdate(item *SparkleItem) {
	if item.Enclosure.SparkleShortVersionString == "v1.13.1-1" {
		item.MinimumSystemVersion = "10.11.0"
	} else if item.Enclosure.SparkleShortVersionString == "v1.19.2-1" {
		item.MinimumSystemVersion = "10.12.0"
	} else if item.Enclosure.SparkleShortVersionString == "v1.27.6-1" {
		item.MinimumSystemVersion = "10.13.0"
	} else if item.Enclosure.SparkleShortVersionString == "v1.30.0-1" {
		item.MinimumSystemVersion = "11.0.0"
	} else if item.Enclosure.SparkleShortVersionString == "v2.0.14-1" {
		item.CriticalUpdate = &CriticalUpdate{}
		item.MinimumSystemVersion = "12.0.0"
	} else {
		// Default others to at least macOS 12 for now to prevent auto updates from older macOS
		// Golang 1.25 needs macOS 12. See https://go.dev/doc/go1.25#darwin
		item.MinimumSystemVersion = "12.0.0"
	}
}
