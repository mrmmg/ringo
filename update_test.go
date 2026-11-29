package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.1", "1.0.0", 1},
		{"0.2.0", "0.10.0", -1},
		{"1.0.0", "1.0.0-rc1", 1},
		{"1.0.0-rc1", "1.0.0-rc2", -1},
		{"1.0.0-rc2", "1.0.0-rc10", -1},
		{"1.0.0-rc.2", "1.0.0-rc.10", -1},
		{"1.0.0-rc1", "1.0.0-rc1", 0},
		{"1.0.0-beta1", "1.0.0-rc1", -1},
		{"1.0.0-rc1", "1.0.1", -1},
		{"v1.0.0", "1.0.0", 0},
		{"1.0.0+build5", "1.0.0", 0},
	} {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compare(%q,%q)=%d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestCheckUpdate(t *testing.T) {
	const body = `[
	 {"tag_name":"v1.1.0-rc1","html_url":"u/rc","prerelease":true},
	 {"tag_name":"v1.0.0","html_url":"u/1.0.0","assets":[
	   {"name":"ringo_1.0.0_windows_amd64_setup.exe","browser_download_url":"d/win.exe"},
	   {"name":"ringo_1.0.0_linux_amd64.AppImage","browser_download_url":"d/linux.AppImage"},
	   {"name":"ringo_1.0.0_macos_universal.dmg","browser_download_url":"d/mac.dmg"},
	   {"name":"SHA256SUMS.txt","browser_download_url":"d/sums"}]},
	 {"tag_name":"v9.0.0","html_url":"u/draft","draft":true},
	 {"tag_name":"v1.0.0-rc1","html_url":"u/1.0.0-rc1","prerelease":true}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }))
	defer srv.Close()
	run := func(cur, goos string) UpdateInfo {
		return checkUpdate(context.Background(), srv.Client(), srv.URL, cur, goos)
	}

	if got := run("1.0.0-rc1", "windows"); !got.Available || got.Latest != "1.1.0-rc1" || got.URL != "u/rc" {
		t.Errorf("rc build sees the newest pre-release: %+v", got)
	}
	got := run("0.9.0", "linux")
	if !got.Available || got.Latest != "1.0.0" || got.DownloadURL != "d/linux.AppImage" {
		t.Errorf("stable build must skip pre-releases and drafts: %+v", got)
	}
	if got := run("0.9.0", "windows"); got.DownloadURL != "d/win.exe" {
		t.Errorf("windows asset: %+v", got)
	}
	if got := run("0.9.0", "darwin"); got.DownloadURL != "d/mac.dmg" {
		t.Errorf("macOS asset: %+v", got)
	}
	if got := run("1.0.0", "linux"); got.Available || got.Error != "" {
		t.Errorf("already latest: %+v", got)
	}
	if got := run("1.1.0-rc1", "linux"); got.Available {
		t.Errorf("already on the newest pre-release: %+v", got)
	}
	if got := run("dev", "linux"); got.Error == "" || got.Available {
		t.Errorf("dev build: %+v", got)
	}
}
