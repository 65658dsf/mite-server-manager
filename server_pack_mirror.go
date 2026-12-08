// Author: NingMeng123
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	packMirrorHost = "mod.mcimirror.top"
	mirrorFilesAPI = "https://" + packMirrorHost + "/curseforge/v1/mods/1807086/files"
	packUserAgent  = "MITE-Server-Manager (+https://github.com/65658dsf/mite-server-manager)"
)

var mainlandPackNetwork = sync.OnceValue(func() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return installerCountry(ctx, http.DefaultClient, installerGeoURL) == "CN"
})

type packHTTPStatus int

func (s packHTTPStatus) Error() string { return fmt.Sprintf("HTTP %d", s) }

func packSourceName(mirror bool) string {
	if mirror {
		return "MCIM"
	}
	return "CurseForge"
}

func (file curseForgeSiteFile) fromMirror() curseForgeSiteFile {
	file.ProjectID, file.Status, file.DateCreated = file.ModID, file.FileStatus, file.FileDate
	if !file.Available {
		file.Status = 0
	}
	return file
}

func packFileEndpoint(client *http.Client, mirror bool, id int, name string) (*http.Client, string) {
	host := curseForgeFileHost
	if mirror {
		host = packMirrorHost
		client = curseForgeClient(client, host, curseForgeFileHost, "edge.forgecdn.net")
	} else {
		client = curseForgeClient(client, host)
	}
	return client, fmt.Sprintf("https://%s/files/%d/%d/%s", host, id/1000, id%1000, name)
}

func mirrorAdditionalPacks(ctx context.Context, client *http.Client, parent curseForgeSiteFile) ([]ServerPackRelease, error) {
	// Some authors publish the server ZIP as an additional file instead of
	// marking it as a server pack. Never treat the client's own ZIP as a server.
	ids := []int{parent.ServerPackFileID}
	if parent.AlternateFileID != parent.ServerPackFileID {
		ids = append(ids, parent.AlternateFileID)
	}
	var releases []ServerPackRelease
	var failure error
	for _, id := range ids {
		if id <= 0 || id == parent.ID {
			continue
		}
		var detail struct {
			Data curseForgeSiteFile `json:"data"`
		}
		url := fmt.Sprintf("%s/%d", mirrorFilesAPI, id)
		err := requestCurseForgeJSON(ctx, curseForgeClient(client, packMirrorHost), url, &detail)
		if err == nil {
			file := detail.Data.fromMirror()
			if file.ParentProjectFileID == 0 && file.IsServerPack && id == parent.ServerPackFileID {
				file.ParentProjectFileID = parent.ID
			}
			if file.ID == id {
				releases = append(releases, matchAdditionalPacks(parent, []curseForgeSiteFile{file})...)
			}
			continue
		}
		if !errors.Is(err, packHTTPStatus(http.StatusNotFound)) {
			failure = err
			continue
		}
		// MCIM often knows the attachment ID but has not indexed its metadata.
		// Probe just the ZIP signature at the exact server filename for this client.
		version := curseClientName.FindStringSubmatch(parent.FileName)[1]
		name := "MITE-Modern-ITE-" + version + "-server.zip"
		size, err := probeMirrorPack(ctx, client, id, name)
		if err != nil {
			// An alternate file may be a different artifact entirely.
			if id != parent.ServerPackFileID && (errors.Is(err, packHTTPStatus(403)) || errors.Is(err, packHTTPStatus(404))) {
				continue
			}
			failure = err
			continue
		}
		release := ServerPackRelease{ID: id, ClientID: parent.ID, Version: version, FileName: name, FileLength: size}
		if validServerPackRelease(release) {
			releases = append(releases, release)
		}
	}
	return releases, failure
}

func probeMirrorPack(ctx context.Context, client *http.Client, id int, name string) (int64, error) {
	client, endpoint := packFileEndpoint(client, true, id, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Range", "bytes=0-3")
	req.Header.Set("User-Agent", packUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	size := resp.ContentLength
	switch resp.StatusCode {
	case http.StatusPartialContent:
		total, ok := strings.CutPrefix(resp.Header.Get("Content-Range"), "bytes 0-3/")
		if !ok {
			return 0, errors.New("unexpected ZIP probe range")
		}
		size, err = strconv.ParseInt(total, 10, 64)
		if err != nil {
			return 0, err
		}
	case http.StatusOK: // Some CDNs ignore Range; close after the first four bytes.
	default:
		return 0, packHTTPStatus(resp.StatusCode)
	}
	var sig [4]byte
	if size < 4 || size > maxServerPackArchiveBytes {
		return 0, errors.New("invalid server ZIP size")
	}
	if _, err = io.ReadFull(resp.Body, sig[:]); err != nil {
		return 0, err
	}
	if string(sig[:]) != "PK\x03\x04" {
		return 0, errors.New("invalid server ZIP signature")
	}
	return size, nil
}

type packCatalog struct {
	releases []ServerPackRelease
	mirror   bool
}

func readPackCatalog(ctx context.Context, client *http.Client, mirrorFirst bool) (packCatalog, error) {
	var partial packCatalog
	var failures []error
	for _, mirror := range []bool{mirrorFirst, !mirrorFirst} {
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		releases, err := listPackSource(attempt, client, mirror)
		cancel()
		if ctx.Err() != nil {
			return packCatalog{}, ctx.Err()
		}
		if err == nil && len(releases) > 0 {
			// A lagging mirror cannot supersede a newer attachment already
			// confirmed by the website before a different request failed.
			if mirror && len(partial.releases) > 0 && partial.releases[0].ClientID > releases[0].ClientID {
				return partial, errors.Join(failures...)
			}
			return packCatalog{releases, mirror}, nil
		}
		if len(releases) > len(partial.releases) {
			partial = packCatalog{releases, mirror}
		}
		if err == nil {
			err = errors.New("no confirmed server packs")
		}
		failures = append(failures, fmt.Errorf("%s: %w", packSourceName(mirror), err))
	}
	return partial, errors.Join(failures...)
}

func getMiteClientChangelog(ctx context.Context, client *http.Client, clientID int) (string, error) {
	if clientID <= 0 {
		return "", errors.New("invalid CurseForge file ID")
	}
	// The website provides changelogs for additional-file releases that MCIM
	// does not always cache. Both APIs use the client file ID.
	var failures []error
	for _, mirror := range []bool{false, true} {
		attempt, cancel := context.WithTimeout(ctx, 6*time.Second)
		body, err := getPackChangelogSource(attempt, client, clientID, mirror)
		cancel()
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err == nil {
			return body, nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", packSourceName(mirror), err))
	}
	return "", errors.Join(failures...)
}

func packDownloadClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 8 * time.Second
	transport.ResponseHeaderTimeout = 10 * time.Second
	return &http.Client{Transport: transport, Timeout: 20 * time.Minute}
}

func downloadMiteServerPack(ctx context.Context, client *http.Client, mirrorFirst bool, release ServerPackRelease, destination string, report func(string, int64, int64)) error {
	if !validServerPackRelease(release) {
		return errors.New("invalid CurseForge server pack metadata")
	}
	var failures []error
	for _, mirror := range []bool{mirrorFirst, !mirrorFirst} {
		if err := ctx.Err(); err != nil {
			return err
		}
		attempt, cancel := context.WithCancel(ctx)
		idle := time.AfterFunc(25*time.Second, cancel)
		err := downloadPackSource(attempt, client, mirror, release, destination, func(phase string, n, total int64) {
			idle.Reset(25 * time.Second)
			if report != nil {
				report(phase, n, total)
			}
		})
		idle.Stop()
		cancel()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var localError *os.PathError
		if errors.As(err, &localError) {
			return err
		}
		if errors.Is(err, context.Canceled) {
			err = errors.New("download stalled")
		}
		failures = append(failures, fmt.Errorf("%s: %w", packSourceName(mirror), err))
	}
	return errors.Join(failures...)
}
