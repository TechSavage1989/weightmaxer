// Package update checks GitHub releases for a newer WeightMaxxer, downloads and
// verifies it, and installs it through a helper process with rollback. It never
// downloads or installs on its own: the app calls Download and Install only
// after the user presses the matching button.
package update

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// AssetName is the legacy Windows download retained for all installed updaters.
	AssetName = "Weightmaxer-win-x64.zip"
	// SumsName lists the SHA-256 of every release download.
	SumsName = "SHA256SUMS.txt"
	// ExeName is the stable launch filename inside AssetName.
	ExeName = "Weightmaxer.exe"
	// BrandedExeName is used only by the primary manual-download package.
	// The updater keeps ExeName and replaces whichever executable is running.
	BrandedExeName = "WeightMaxxer.exe"

	maxZipSize  = 64 << 20
	maxSumsSize = 64 << 10
	maxAPISize  = 1 << 20
)

// Owners lists the GitHub accounts whose copy of the repository may publish
// WeightMaxxer releases. The repository is moving from the TechSavage1989 user
// account to the TechSavageWorks organization. GitHub then redirects the old
// API and download addresses, and the release JSON names the new owner, so
// both are accepted. The feed itself is still requested from the old owner,
// which keeps working before and after the move.
var Owners = []string{"TechSavage1989", "TechSavageWorks"}

// Config says where releases come from and which hosts may serve them.
type Config struct {
	APIBase     string // https://api.github.com
	Owner, Repo string
	// DownloadPrefixes: every asset URL must equal one of these + "v<version>/" + name.
	DownloadPrefixes []string
	// ReleasesPages: "Read more" links must start with one of these.
	ReleasesPages []string
	AllowedHosts  map[string]bool
	UserAgent     string
	TLS           *tls.Config
}

// RepoURLs returns base + "/" + owner + "/" + repo + suffix for every accepted owner.
func RepoURLs(base, repo, suffix string) []string {
	out := make([]string, 0, len(Owners))
	for _, o := range Owners {
		out = append(out, base+"/"+o+"/"+repo+suffix)
	}
	return out
}

// IsReleasesPage reports whether link is a release page of this repository
// under one of the accepted owners, safe to open in the browser.
func (c Config) IsReleasesPage(link string) bool {
	for _, p := range c.ReleasesPages {
		if p != "" && strings.HasPrefix(link, p) {
			return true
		}
	}
	return false
}

// isAssetURL reports whether raw is exactly the expected download address of
// asset name in release ver under one of the accepted owners.
func (c Config) isAssetURL(raw, ver, name string) bool {
	for _, p := range c.DownloadPrefixes {
		if p != "" && raw == p+"v"+ver+"/"+name {
			return true
		}
	}
	return false
}

// Production is the public GitHub release feed.
func Production(currentVersion string) Config {
	c := Config{
		APIBase:          "https://api.github.com",
		Owner:            "TechSavage1989",
		Repo:             "weightmaxer",
		DownloadPrefixes: RepoURLs("https://github.com", "weightmaxer", "/releases/download/"),
		ReleasesPages:    RepoURLs("https://github.com", "weightmaxer", "/releases/"),
		AllowedHosts: map[string]bool{
			"api.github.com":                        true,
			"github.com":                            true,
			"objects.githubusercontent.com":         true,
			"release-assets.githubusercontent.com":  true,
			"github-releases.githubusercontent.com": true,
		},
		UserAgent: "WeightMaxxer/" + currentVersion + " (update check)",
	}
	applyTestOverrides(&c)
	return c
}

func (c Config) checkURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" {
		return fmt.Errorf("refusing non-HTTPS address %s", u.Redacted())
	}
	if u.User != nil || !c.AllowedHosts[strings.ToLower(u.Hostname())] {
		return fmt.Errorf("refusing download from untrusted host %q", u.Hostname())
	}
	return nil
}

func (c Config) client(timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if c.TLS != nil {
		tr.TLSClientConfig = c.TLS
	}
	tr.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return c.checkURL(req.URL.String())
		},
	}
}
