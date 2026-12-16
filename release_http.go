// Author: NingMeng123
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const releaseUserAgent = "MITE-Server-Manager (+https://github.com/65658dsf/mite-server-manager)"

var mainlandNetwork = sync.OnceValue(func() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return installerCountry(ctx, http.DefaultClient, installerGeoURL) == "CN"
})

type releaseHTTPStatus int

func (s releaseHTTPStatus) Error() string { return fmt.Sprintf("HTTP %d", s) }

type downloadProgressWriter struct {
	writer          io.Writer
	received, total int64
	report          func(string, int64, int64)
}

func (writer *downloadProgressWriter) Write(data []byte) (int, error) {
	count, err := writer.writer.Write(data)
	writer.received += int64(count)
	writer.notify("downloading")
	return count, err
}

func (writer *downloadProgressWriter) notify(phase string) {
	if writer.report != nil {
		writer.report(phase, min(writer.received, writer.total), writer.total)
	}
}

func releaseClient(client *http.Client, hosts ...string) *http.Client {
	if client == nil {
		client = http.DefaultClient
	}
	restricted := *client
	restricted.CheckRedirect = func(request *http.Request, previous []*http.Request) error {
		if request.URL.Scheme != "https" || !slices.Contains(hosts, strings.ToLower(request.URL.Host)) ||
			request.URL.User != nil || len(previous) >= 4 {
			return errors.New("unexpected release redirect")
		}
		if client.CheckRedirect != nil {
			return client.CheckRedirect(request, previous)
		}
		return nil
	}
	return &restricted
}

func requestReleaseJSON(ctx context.Context, client *http.Client, endpoint string, output any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", releaseUserAgent)
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return releaseHTTPStatus(response.StatusCode)
	}
	const maxResponseSize = 2 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return err
	}
	if len(body) > maxResponseSize {
		return errors.New("release metadata is too large")
	}
	if err := json.Unmarshal(body, output); err != nil {
		return fmt.Errorf("invalid release metadata: %w", err)
	}
	return nil
}

func releaseDownloadClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 8 * time.Second
	transport.ResponseHeaderTimeout = 10 * time.Second
	return &http.Client{Transport: transport, Timeout: 20 * time.Minute}
}

type downloadReport func(phase string, received, total int64)

// Each source starts from scratch. A stalled transfer may fall back, but
// explicit cancellation and local write failures must stop both attempts.
func downloadWithFallback(ctx context.Context, mirrorFirst bool, sourceName func(bool) string, report downloadReport,
	download func(context.Context, bool, downloadReport) error) error {
	var failures []error
	for _, mirror := range []bool{mirrorFirst, !mirrorFirst} {
		if err := ctx.Err(); err != nil {
			return err
		}
		attempt, cancel := context.WithCancel(ctx)
		idle := time.AfterFunc(25*time.Second, cancel)
		err := download(attempt, mirror, func(phase string, n, total int64) {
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
		failures = append(failures, fmt.Errorf("%s: %w", sourceName(mirror), err))
	}
	return errors.Join(failures...)
}
