package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const releasesAPI = "https://api.github.com/repos/mrmmg/ringo/releases?per_page=20"

// UpdateInfo is the result of a check against the GitHub releases.
type UpdateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	// URL is the release page; DownloadURL is the installer for this OS (may be empty).
	URL         string `json:"url"`
	DownloadURL string `json:"downloadUrl"`
	// Error is set when the check could not be completed.
	Error string `json:"error"`
}

type githubRelease struct {
	Tag        string `json:"tag_name"`
	URL        string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// UpdateService asks the public GitHub releases API whether a newer version exists.
type UpdateService struct {
	client *http.Client
	api    string
}

func NewUpdateService() *UpdateService {
	return &UpdateService{client: &http.Client{Timeout: 8 * time.Second}, api: releasesAPI}
}

// Check returns the newest release newer than the running version. Stable
// builds only see stable releases; a pre-release build also sees pre-releases.
func (u *UpdateService) Check() UpdateInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return checkUpdate(ctx, u.client, u.api, Version, runtime.GOOS)
}

func checkUpdate(ctx context.Context, client *http.Client, api, current, goos string) UpdateInfo {
	info := UpdateInfo{Current: current}
	if _, ok := parseVersion(current); !ok {
		info.Error = "development build"
		return info
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ringo/"+current)
	resp, err := client.Do(req)
	if err != nil {
		info.Error = "could not reach GitHub"
		return info
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		info.Error = fmt.Sprintf("GitHub answered %s", resp.Status)
		return info
	}
	var list []githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		info.Error = "unexpected answer from GitHub"
		return info
	}
	curPre := isPrerelease(current)
	best := current
	var bestRel *githubRelease
	for i, r := range list {
		v := strings.TrimPrefix(r.Tag, "v")
		if r.Draft {
			continue
		}
		if _, ok := parseVersion(v); !ok || (r.Prerelease && !curPre) {
			continue
		}
		if compareVersions(v, best) > 0 {
			best, bestRel = v, &list[i]
		}
	}
	info.Latest = best
	if bestRel != nil {
		info.Available, info.URL = true, bestRel.URL
		info.DownloadURL = assetFor(bestRel, goos)
	}
	return info
}

// assetFor picks the installer for an OS from the release assets, which are
// named ringo_<version>_<linux|windows|macos>_<arch>[_setup].<ext>.
func assetFor(r *githubRelease, goos string) string {
	key, ext := "", ""
	switch goos {
	case "windows":
		key, ext = "_windows_", ".exe"
	case "linux":
		key, ext = "_linux_", ".AppImage"
	case "darwin":
		key, ext = "_macos_", ".dmg"
	default:
		return ""
	}
	for _, a := range r.Assets {
		if strings.Contains(a.Name, key) && strings.HasSuffix(a.Name, ext) {
			return a.URL
		}
	}
	return ""
}

type semver struct {
	core [3]int
	pre  []string
}

func parseVersion(s string) (semver, bool) {
	s = strings.TrimPrefix(s, "v")
	s, _, _ = strings.Cut(s, "+") // build metadata never affects precedence
	core, pre, _ := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	var v semver
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return semver{}, false
		}
		v.core[i] = n
	}
	if pre != "" {
		v.pre = strings.Split(pre, ".")
	}
	return v, true
}

func isPrerelease(s string) bool {
	v, ok := parseVersion(s)
	return ok && len(v.pre) > 0
}

var alnum = regexp.MustCompile(`^([A-Za-z-]+)(\d+)$`)

// comparePre orders two pre-release identifiers. "rc2" < "rc10": a shared
// letter prefix followed by a number compares numerically (so X.Y.Z-rc1 works
// as well as X.Y.Z-rc.1).
func comparePre(p, q string) int {
	pn, errP := strconv.Atoi(p)
	qn, errQ := strconv.Atoi(q)
	switch {
	case errP == nil && errQ == nil:
		return cmpInt(pn, qn)
	case errP == nil: // numeric identifiers rank below alphanumeric ones
		return -1
	case errQ == nil:
		return 1
	}
	if a, b := alnum.FindStringSubmatch(p), alnum.FindStringSubmatch(q); a != nil && b != nil && a[1] == b[1] {
		x, _ := strconv.Atoi(a[2])
		y, _ := strconv.Atoi(b[2])
		return cmpInt(x, y)
	}
	return strings.Compare(p, q)
}

// compareVersions orders two semantic versions (-1, 0, 1); unparsable input
// compares as equal.
func compareVersions(a, b string) int {
	x, okA := parseVersion(a)
	y, okB := parseVersion(b)
	if !okA || !okB {
		return 0
	}
	for i := range x.core {
		if x.core[i] != y.core[i] {
			return cmpInt(x.core[i], y.core[i])
		}
	}
	// A release outranks its own pre-releases.
	if len(x.pre) == 0 || len(y.pre) == 0 {
		return cmpInt(len(y.pre), len(x.pre))
	}
	for i := 0; i < len(x.pre) && i < len(y.pre); i++ {
		if c := comparePre(x.pre[i], y.pre[i]); c != 0 {
			return c
		}
	}
	return cmpInt(len(x.pre), len(y.pre))
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
