// Author: NingMeng123
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const managerTestData = "MZ test executable"

func managerTestJSON(tag string) string {
	return fmt.Sprintf(`{"tag_name":%q,"body":"Release notes","assets":[
		{"name":"unrelated.exe","state":"uploaded","size":24},
		{"name":"MITE-Server-Manager.exe","state":"uploaded","size":%d,"digest":"sha256:%x",
		"browser_download_url":"https://github.com/65658dsf/mite-server-manager/releases/download/%s/MITE-Server-Manager.exe"}]}`,
		tag, len(managerTestData), sha256.Sum256([]byte(managerTestData)), tag)
}

func testManagerRelease(t *testing.T, body string) githubRelease {
	t.Helper()
	var r githubRelease
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestManagerReleaseVersionsAndAssets(t *testing.T) {
	for _, tc := range []struct {
		tag   string
		newer bool
	}{{"v1.10.0", true}, {"2.0.0", true}, {"v1.9.10", true}, {"v1.9.9", false}, {"v1.8.12", false}} {
		update, err := testManagerRelease(t, managerTestJSON(tc.tag)).update("1.9.9", true)
		if err != nil || update.Available != tc.newer || update.Version != strings.TrimPrefix(tc.tag, "v") ||
			!update.FromMirror || (update.FileLength > 0) != tc.newer {
			t.Fatalf("%s: %+v %v", tc.tag, update, err)
		}
	}
	for _, tag := range []string{"", "latest", "1.2", "v2.0.0-beta", "v02.0.0", "v1.65536.0", "v3.0.0/../../other"} {
		if _, err := (githubRelease{Tag: tag}).update("1.0.0", false); err == nil {
			t.Errorf("accepted invalid tag %q", tag)
		}
	}
	for _, release := range []githubRelease{{Tag: "v2.0.0", Draft: true}, {Tag: "v2.0.0", Prerelease: true}} {
		if _, err := release.update("1.0.0", false); err == nil {
			t.Errorf("accepted unpublished release %+v", release)
		}
	}
	for _, sub := range [][2]string{{"github.com/", "example.com/"}, {"sha256:", "sha1:"}, {"uploaded", "pending"}, {"MITE-Server-Manager.exe", "other.exe"}, {`"size":18`, `"size":999999999`}} {
		body := strings.ReplaceAll(managerTestJSON("v1.2.3"), sub[0], sub[1])
		update, err := testManagerRelease(t, body).update("1.0.0", false)
		if err != nil || !update.Available || update.FileLength != 0 {
			t.Errorf("invalid asset should allow only manual download: %+v %v", update, err)
		}
	}
}

func TestManagerCheckFallback(t *testing.T) {
	const mirrorURL = "https://" + managerAPIProxy + "/" + managerLatestAPI
	for _, first := range []bool{false, true} {
		var visited []string
		client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
			visited = append(visited, r.URL.String())
			if r.Header.Get("Authorization") != "" || r.Header.Get("User-Agent") == "" {
				t.Error("unexpected release request headers")
			}
			if len(visited) == 1 {
				return packTestResponse(503, ""), nil
			}
			return packTestResponse(200, managerTestJSON("v1.2.3")), nil
		})}
		update, err := checkManagerRelease(t.Context(), client, "1.0.0", first)
		if err != nil || !update.Available || update.FromMirror == first || update.Notes != "Release notes" || len(visited) != 2 ||
			(visited[0] == mirrorURL) != first || (visited[1] == managerLatestAPI) != first || (visited[1] == mirrorURL) == first {
			t.Fatalf("mirror first %v: %+v %v %v", first, update, visited, err)
		}
	}
}

func TestManagerCheckMirrorLagAndMissingRelease(t *testing.T) {
	for _, tc := range []struct {
		mirror, official int
		version          string
		wantErr          bool
	}{{200, 200, "1.2.3", false}, {404, 200, "1.2.3", false}, {200, 503, "1.0.0", false}, {404, 404, "", false}, {503, 503, "", true}} {
		client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == managerAPIProxy {
				return packTestResponse(tc.mirror, managerTestJSON("v1.0.0")), nil
			}
			return packTestResponse(tc.official, managerTestJSON("v1.2.3")), nil
		})}
		update, err := checkManagerRelease(t.Context(), client, "1.0.0", true)
		if (err != nil) != tc.wantErr || update.Version != tc.version || update.Available != (tc.version == "1.2.3") {
			t.Errorf("%+v: %+v %v", tc, update, err)
		}
	}
}

func TestManagerDownloadVerifiedFallback(t *testing.T) {
	u, err := testManagerRelease(t, managerTestJSON("v1.0.1")).update("1.0.0", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, first := range []bool{true, false} {
		dir := t.TempDir()
		dest := filepath.Join(dir, managerAsset)
		var urls []string
		client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
			urls = append(urls, r.URL.String())
			if len(urls) == 1 {
				return packTestResponse(200, strings.Repeat("x", len(managerTestData))), nil
			}
			return packTestResponse(200, managerTestData), nil
		})}
		if err := downloadManager(t.Context(), client, first, u, dest, nil); err != nil {
			t.Fatal(err)
		}
		mirror := "https://" + managerFileProxy + "/" + u.assetURL()
		if len(urls) != 2 || (urls[0] == mirror) != first || (urls[1] == mirror) == first || (urls[1] == u.assetURL()) != first {
			t.Fatal(urls)
		}
		got, err := os.ReadFile(dest)
		if err != nil || string(got) != managerTestData {
			t.Fatal("incorrect file", err)
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
			t.Fatal("partial file left behind", err)
		}
	}
}

func TestManagerDownloadRejectsUnsafeFiles(t *testing.T) {
	u, err := testManagerRelease(t, managerTestJSON("v1.0.1")).update("1.0.0", false)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	dest := filepath.Join(dir, managerAsset)
	for _, body := range []string{"", managerTestData + "x", strings.Repeat("X", len(managerTestData))} {
		client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
			res := packTestResponse(200, body)
			res.ContentLength = -1
			return res, nil
		})}
		if err := downloadManager(t.Context(), client, true, u, dest, nil); err == nil {
			t.Fatal("accepted invalid file")
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Fatal("failed download left a file", err)
		}
	}
	if err := os.WriteFile(dest, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := saveManagerDownload(t.Context(), strings.NewReader(managerTestData), u, dest, nil); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected an existing file error: %v", err)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "previous" {
		t.Fatal("overwrote existing executable")
	}
}

func TestManagerDownloadCancellationAndRedirect(t *testing.T) {
	u, err := testManagerRelease(t, managerTestJSON("v1.0.1")).update("1.0.0", false)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	dest := filepath.Join(dir, managerAsset)
	calls := 0
	client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host == "unrelated.example" {
			t.Fatal("followed an untrusted redirect")
		}
		res := packTestResponse(302, "")
		res.Header.Set("Location", "https://unrelated.example/download")
		return res, nil
	})}
	if err := downloadManager(t.Context(), client, false, u, dest, nil); err == nil || calls != 2 {
		t.Fatal("expected two rejected redirects", calls, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client.Transport = packTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		return packTestResponse(200, managerTestData), nil
	})
	err = downloadManager(ctx, client, true, u, dest, func(_ string, n, _ int64) {
		if n > 0 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || calls != 3 {
		t.Fatalf("continued after cancellation: %v, calls: %d", err, calls)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatal("cancellation left a file", err)
	}
}

func TestManagerUpdateDoesNotRequireServer(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	a := newApp([]string{"--server", t.TempDir()})
	if got := a.GetRuntime(); got.Directory != "" || got.ManagerVersion != managerVersion || got.ManagerVersion == "" {
		t.Fatalf("unexpected settings %+v", got)
	}
	if _, err := a.DownloadManagerUpdate("2.0.0"); err == nil {
		t.Fatal("allowed a download before checking")
	}
	a.checkedManager = &ManagerUpdate{Version: "2.0.0"}
	if _, err := a.DownloadManagerUpdate("2.1.0"); err == nil {
		t.Fatal("allowed a version other than the one checked")
	}
}
