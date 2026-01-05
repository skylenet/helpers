package main

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Atom feed structures
type atomFeed struct {
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	ID      string    `xml:"id"`
	Updated time.Time `xml:"updated"`
	Title   string    `xml:"title"`
	Link    atomLink  `xml:"link"`
	Content string    `xml:"content"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
}

// ClientVersion holds the fetched version info for a client
type ClientVersion struct {
	Client      Client
	Version     string
	ReleaseName string
	PublishedAt time.Time
	URL         string
	Prerelease  bool
	Error       error
}

// Fetcher handles GitHub release fetching via Atom feeds
type Fetcher struct {
	httpClient *http.Client
}

// NewFetcher creates a new fetcher
func NewFetcher(timeout time.Duration) *Fetcher {
	return &Fetcher{
		httpClient: &http.Client{Timeout: timeout},
	}
}

// FetchLatestRelease fetches the latest release for a given repo using the Atom feed
func (f *Fetcher) FetchLatestRelease(repo string) (*ClientVersion, error) {
	url := fmt.Sprintf("https://github.com/%s/releases.atom", repo)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "eth-client-versions")

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("no releases found")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	var feed atomFeed
	if err := xml.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, fmt.Errorf("parse error: %v", err)
	}

	if len(feed.Entries) == 0 {
		return nil, fmt.Errorf("no releases found")
	}

	// Find the first stable release (skip pre-releases, nightlies, unstable)
	var entry *atomEntry
	for i := range feed.Entries {
		e := &feed.Entries[i]
		version := extractVersion(e)
		if !isPrerelease(version) {
			entry = e
			break
		}
	}

	// If no stable release found, use the first one
	if entry == nil {
		entry = &feed.Entries[0]
	}

	version := extractVersion(entry)
	prerelease := isPrerelease(version)

	return &ClientVersion{
		Version:     version,
		ReleaseName: entry.Title,
		PublishedAt: entry.Updated,
		URL:         entry.Link.Href,
		Prerelease:  prerelease,
	}, nil
}

// extractVersion extracts the version tag from an Atom entry
func extractVersion(entry *atomEntry) string {
	if entry.Link.Href != "" {
		parts := strings.Split(entry.Link.Href, "/tag/")
		if len(parts) == 2 {
			return parts[1]
		}
	}
	return entry.Title
}

// isPrerelease checks if a version string indicates a pre-release
func isPrerelease(version string) bool {
	v := strings.ToLower(version)
	return strings.Contains(v, "-rc") ||
		strings.Contains(v, "-alpha") ||
		strings.Contains(v, "-beta") ||
		strings.Contains(v, "-pre") ||
		strings.Contains(v, "unstable") ||
		strings.Contains(v, "nightly")
}
