// Author: NingMeng123
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

func (a *App) CheckManagerUpdate(source string) (ManagerUpdate, error) {
	a.mu.Lock()
	if a.managerChecking || a.cancelManager != nil || a.closing.Load() {
		a.mu.Unlock()
		return ManagerUpdate{}, errors.New(a.text("请等待当前操作完成。", "Wait for the current operation to finish."))
	}
	a.managerChecking, a.checkedManager = true, nil
	a.mu.Unlock()

	mirrorFirst := source == "mirror" || (source != "github" && mainlandNetwork())
	update, err := checkManagerRelease(context.Background(), http.DefaultClient, managerVersion, mirrorFirst)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.managerChecking = false
	if err != nil {
		return ManagerUpdate{}, err
	}
	if update.Available && update.FileLength > 0 {
		update.mirrorFirst = mirrorFirst
		a.checkedManager = &update
	}
	return update, nil
}

func (a *App) OpenManagerReleases() {
	runtime.BrowserOpenURL(a.windowContext(), managerReleasesURL)
}

// Only the native folder picker selects the destination. The web UI cannot
// supply a path, URL, checksum, or a release the backend hasn't checked.
func (a *App) DownloadManagerUpdate(version string) (string, error) {
	a.mu.Lock()
	update := a.checkedManager
	if update == nil || update.Version != version || a.cancelManager != nil || a.closing.Load() {
		a.mu.Unlock()
		return "", errors.New(a.text("请重新检查管理器更新。", "Check for manager updates again."))
	}
	a.mu.Unlock()

	window := a.windowContext()
	downloads, _ := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	dir, err := runtime.OpenDirectoryDialog(window, runtime.OpenDialogOptions{
		Title:            a.text("选择新版管理器的保存目录", "Choose where to save the new manager"),
		DefaultDirectory: downloads, CanCreateDirectories: true,
	})
	if err != nil || dir == "" {
		return "", err
	}
	dest := filepath.Join(dir, "MITE-Server-Manager-v"+version+".exe")
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			err = fmt.Errorf(a.text("文件已存在，请选择其他目录。%s", "The file already exists. Choose another folder. %s"), dest)
		}
		return "", err
	}

	a.mu.Lock()
	if a.checkedManager != update || a.cancelManager != nil || a.closing.Load() {
		a.mu.Unlock()
		return "", errors.New(a.text("请重新检查管理器更新。", "Check for manager updates again."))
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	a.cancelManager, a.managerDone = cancel, done
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		a.cancelManager, a.managerDone = nil, nil
		close(done)
		a.mu.Unlock()
	}()

	client := releaseDownloadClient()
	defer client.CloseIdleConnections()
	var last time.Time
	err = downloadManager(ctx, client, update.mirrorFirst, *update, dest, func(source string, n, total int64) {
		if n > 0 && n < total && time.Since(last) < 100*time.Millisecond {
			return
		}
		last = time.Now()
		runtime.EventsEmit(window, "manager-download", source, n)
	})
	if errors.Is(err, context.Canceled) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return dest, nil
}

func (a *App) CancelManagerDownload() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancelManager != nil {
		a.cancelManager()
	}
}

func (a *App) shutdown(context.Context) {
	a.mu.Lock()
	done := a.managerDone
	if a.cancelManager != nil {
		a.cancelManager()
	}
	a.mu.Unlock()
	if done != nil {
		<-done
	}
}
