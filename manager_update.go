// Author: NingMeng123
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const (
	managerRepository  = "65658dsf/mite-server-manager"
	managerReleasesURL = "https://github.com/" + managerRepository + "/releases"
	managerLatestAPI   = "https://api.github.com/repos/" + managerRepository + "/releases/latest"
	managerAsset       = "MITE-Server-Manager.exe"
	// Keep the checksum and the executable on separate mirror services.
	managerAPIProxy  = "gh-proxy.org"
	managerFileProxy = "ghfast.top"
	maxManagerSize   = 128 << 20
)

// Release builds set this with -ldflags. Untagged go builds are development builds.
var managerVersion = "0.0.0"

// Each component must fit the Windows VERSIONINFO fields written by build.ps1.
func validManagerVersion(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if _, err := strconv.ParseUint(part, 10, 16); err != nil || (len(part) > 1 && part[0] == '0') {
			return false
		}
	}
	return true
}

type ManagerUpdate struct {
	Version     string `json:"version"`
	Available   bool   `json:"available"`
	FromMirror  bool   `json:"fromMirror"`
	Notes       string `json:"notes"`
	FileLength  int64  `json:"fileLength"`
	tag         string
	digest      string
	mirrorFirst bool
}

type githubRelease struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Body       string `json:"body"`
	Assets     []struct {
		Name   string `json:"name"`
		State  string `json:"state"`
		Size   int64  `json:"size"`
		Digest string `json:"digest"`
		URL    string `json:"browser_download_url"`
	} `json:"assets"`
}

func (u ManagerUpdate) assetURL() string {
	return managerReleasesURL + "/download/" + u.tag + "/" + managerAsset
}

func (r githubRelease) update(current string, mirror bool) (ManagerUpdate, error) {
	version := strings.TrimPrefix(r.Tag, "v")
	if r.Draft || r.Prerelease || !validManagerVersion(version) || !validManagerVersion(current) {
		return ManagerUpdate{}, errors.New("expected a stable vX.Y.Z release")
	}
	u := ManagerUpdate{Version: version, FromMirror: mirror, tag: r.Tag}
	u.Available = compareVersionNumbers(strings.Split(version, "."), strings.Split(current, ".")) > 0
	if !u.Available {
		return u, nil
	}
	u.Notes = strings.TrimSpace(r.Body)
	for _, asset := range r.Assets {
		if asset.Name != managerAsset || asset.State != "uploaded" || asset.URL != u.assetURL() ||
			asset.Size <= 0 || asset.Size > maxManagerSize {
			continue
		}
		digest, ok := strings.CutPrefix(asset.Digest, "sha256:")
		if raw, err := hex.DecodeString(digest); ok && err == nil && len(raw) == sha256.Size {
			u.FileLength, u.digest = asset.Size, strings.ToLower(digest)
			break
		}
	}
	return u, nil
}

func checkManagerRelease(ctx context.Context, client *http.Client, current string, mirrorFirst bool) (ManagerUpdate, error) {
	var cached *ManagerUpdate
	var failures []error
	for _, mirror := range []bool{mirrorFirst, !mirrorFirst} {
		host, endpoint := "api.github.com", managerLatestAPI
		if mirror {
			host, endpoint = managerAPIProxy, "https://"+managerAPIProxy+"/"+endpoint
		}
		var release githubRelease
		attempt, cancel := context.WithTimeout(ctx, 7*time.Second)
		err := requestReleaseJSON(attempt, releaseClient(client, host), endpoint, &release)
		cancel()
		if ctx.Err() != nil {
			return ManagerUpdate{}, ctx.Err()
		}
		if errors.Is(err, releaseHTTPStatus(http.StatusNotFound)) {
			// A mirror may have cached a 404 before the first release.
			if !mirror {
				return ManagerUpdate{}, nil
			}
			continue
		}
		var update ManagerUpdate
		if err == nil {
			update, err = release.update(current, mirror)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", host, err))
			continue
		}
		// Confirm a stale or incomplete mirror response with GitHub when possible.
		if mirror && mirrorFirst && (!update.Available || update.FileLength == 0) {
			cached = &update
			continue
		}
		return update, nil
	}
	if cached != nil {
		return *cached, nil
	}
	return ManagerUpdate{}, errors.Join(failures...)
}

func managerFileSource(mirror bool) string {
	if mirror {
		return "GHFast"
	}
	return "GitHub"
}

func downloadManager(ctx context.Context, client *http.Client, mirrorFirst bool, update ManagerUpdate, destination string, report downloadReport) error {
	if !update.Available || !validManagerVersion(update.Version) || strings.TrimPrefix(update.tag, "v") != update.Version ||
		update.FileLength <= 0 || update.FileLength > maxManagerSize || len(update.digest) != 2*sha256.Size {
		return errors.New("no verified manager release")
	}
	var source string
	reportBytes := func(_ string, received, total int64) {
		if report != nil {
			report(source, received, total)
		}
	}
	return downloadWithFallback(ctx, mirrorFirst, managerFileSource, reportBytes, func(attempt context.Context, mirror bool, progress downloadReport) error {
		endpoint := update.assetURL()
		hosts := []string{"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"}
		if mirror {
			endpoint = "https://" + managerFileProxy + "/" + endpoint
			hosts = append(hosts, managerFileProxy)
		}
		source = managerFileSource(mirror)
		progress("downloading", 0, update.FileLength)
		req, err := http.NewRequestWithContext(attempt, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", releaseUserAgent)
		res, err := releaseClient(client, hosts...).Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return releaseHTTPStatus(res.StatusCode)
		}
		if res.ContentLength >= 0 && res.ContentLength != update.FileLength {
			return errors.New("unexpected manager file size")
		}
		return saveManagerDownload(attempt, res.Body, update, destination, progress)
	})
}

func saveManagerDownload(ctx context.Context, body io.Reader, update ManagerUpdate, destination string, progress downloadReport) error {
	file, err := os.CreateTemp(filepath.Dir(destination), ".mite-manager-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	hash := sha256.New()
	writer := &downloadProgressWriter{writer: io.MultiWriter(file, hash), total: update.FileLength, report: progress}
	n, err := io.Copy(writer, io.LimitReader(body, update.FileLength+1))
	if err != nil {
		return err
	}
	if n != update.FileLength || hex.EncodeToString(hash.Sum(nil)) != update.digest {
		return errors.New("manager file size or SHA-256 verification failed")
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// MoveFile fails if the target already exists, including a racing download.
	from, err := windows.UTF16PtrFromString(file.Name())
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	if err := windows.MoveFile(from, to); err != nil {
		return &os.PathError{Op: "save", Path: destination, Err: err}
	}
	return nil
}
