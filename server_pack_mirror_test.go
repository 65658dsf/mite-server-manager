// Author: NingMeng123
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type packTestTransport func(*http.Request) (*http.Response, error)

func (fn packTestTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func packTestResponse(status int, content string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(content)), ContentLength: int64(len(content))}
}

func TestMirrorCatalogResolvesAdditionalFilesWithoutWebsite(t *testing.T) {
	const clients = `{"data":[{"id":8100100,"modId":1807086,"fileName":"MITE-Modern-ITE-0.5.0-CurseForge.zip","alternateFileId":8100200,"fileStatus":4,"isAvailable":true,"releaseType":1,"gameVersions":["NeoForge","1.21.1"]}]}`
	client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.URL.Host == curseForgeSiteHost:
			return nil, errors.New("website unreachable")
		case r.URL.Host == packMirrorHost && strings.HasSuffix(r.URL.Path, "/1807086/files"):
			return packTestResponse(200, clients), nil
		case r.URL.Host == packMirrorHost && strings.HasSuffix(r.URL.Path, "/files/8100200"):
			return packTestResponse(404, ""), nil
		case r.URL.Host == packMirrorHost && r.URL.Path == "/files/8100/200/MITE-Modern-ITE-0.5.0-server.zip":
			if r.Header.Get("Range") != "bytes=0-3" {
				return nil, errors.New("expected bounded probe")
			}
			resp := packTestResponse(302, "")
			resp.Header.Set("Location", "https://"+curseForgeFileHost+r.URL.Path)
			return resp, nil
		case r.URL.Host == curseForgeFileHost:
			resp := packTestResponse(206, "PK\x03\x04")
			resp.Header.Set("Content-Range", "bytes 0-3/12000")
			return resp, nil
		default:
			return nil, fmt.Errorf("unexpected URL %s", r.URL)
		}
	})}
	for _, first := range []bool{true, false} {
		catalog, err := readPackCatalog(context.Background(), client, first)
		if err != nil || !catalog.mirror || len(catalog.releases) != 1 {
			t.Fatalf("catalog: %+v %v", catalog, err)
		}
		r := catalog.releases[0]
		if r.ID != 8100200 || r.ClientID != 8100100 || r.Version != "0.5.0" || r.FileLength != 12000 {
			t.Fatal(r)
		}
	}
}

func TestUnconfirmedMirrorLatestCannotReportUpToDate(t *testing.T) {
	const common = `"modId":1807086,"fileStatus":4,"isAvailable":true,"releaseType":1,"gameVersions":["1.21.1","NeoForge"]`
	parents := `{"data":[{"id":11,"fileName":"MITE-Modern-ITE-0.5.1-CurseForge.zip",` + common + `},
	{"id":9,"serverPackFileId":10,"fileName":"MITE-Modern-ITE-0.5.0-CurseForge.zip",` + common + `}]}`
	child := `{"data":{"id":10,"parentProjectFileId":9,"fileName":"MITE-Modern-ITE-0.5.0-server.zip","fileLength":12000,` + common + `}}`
	client := &http.Client{Transport: packTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != packMirrorHost {
			return packTestResponse(503, ""), nil
		}
		if strings.HasSuffix(r.URL.Path, "/10") {
			return packTestResponse(200, child), nil
		}
		return packTestResponse(200, parents), nil
	})}
	catalog, err := readPackCatalog(context.Background(), client, true)
	if err == nil || len(catalog.releases) != 1 || catalog.releases[0].ID != 10 {
		t.Fatalf("unconfirmed catalog %+v %v", catalog, err)
	}
}

func TestServerPackDownloadRetriesFreshVerifiedArchive(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range []string{"server.properties", "start.bat", "install.bat", "neoforge-21.1.259-installer.jar", "mods/MITE-Modern-0.4.3.jar", "mods/MITE-Modern-ITE-0.4.3.jar"} {
		if _, err := z.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	good := b.String()
	r := ServerPackRelease{ID: 11, ClientID: 10, Version: "0.4.3", FileName: "MITE-Modern-ITE-0.4.3-server.zip", FileLength: int64(len(good)), SHA1: fmt.Sprintf("%x", sha1.Sum([]byte(good)))}
	for _, first := range []bool{true, false} {
		dir := t.TempDir()
		var hosts []string
		client := &http.Client{Transport: packTestTransport(func(req *http.Request) (*http.Response, error) {
			hosts = append(hosts, req.URL.Host)
			if len(hosts) == 1 {
				return packTestResponse(200, strings.Repeat("x", len(good))), nil
			}
			return packTestResponse(200, good), nil
		})}
		dest := filepath.Join(dir, "server.zip")
		if err := downloadMiteServerPack(context.Background(), client, first, r, dest, nil); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(dest)
		if err != nil || string(data) != good {
			t.Fatal("bad published archive", err)
		}
		if len(hosts) != 2 || (hosts[0] == packMirrorHost) != first || hosts[0] == hosts[1] {
			t.Fatal(hosts)
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != 1 {
			t.Fatal("partial download left behind", err)
		}
	}
}

func TestPackMirrorRejectsForeignRedirectAndStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := &http.Client{Transport: packTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != packMirrorHost {
			t.Error("contacted unexpected host", req.URL.Host)
		}
		resp := packTestResponse(302, "")
		resp.Header.Set("Location", "https://unrelated.example/file.zip")
		return resp, nil
	})}
	if _, err := probeMirrorPack(ctx, client, 12345, "file.zip"); err == nil {
		t.Fatal("unexpected redirect allowed")
	}
	cancel()
	r := ServerPackRelease{ID: 11, ClientID: 10, Version: "0.4.3", FileName: "MITE-Modern-ITE-0.4.3-server.zip", FileLength: 1024}
	if err := downloadMiteServerPack(ctx, client, false, r, filepath.Join(t.TempDir(), "out"), nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
