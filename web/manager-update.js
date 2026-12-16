// Author: NingMeng123
export function mountManagerUpdate(api, version, t, formatSize, errorMessage) {
  const el = name => document.getElementById('manager-' + name);
  const dialog = el('dialog');
  const source = el('source');
  let release;
  let checking = false;
  let downloading = false;
  let problem = '';
  let path = '';
  let transfer = null;

  function statusText() {
    if (checking) return t('正在检查管理器更新…', 'Checking for manager updates…');
    if (!release) return t('无法检查管理器更新。', 'Could not check for manager updates. ') + problem;
    if (!release.version) return t('GitHub 暂无正式版。', 'No stable releases on GitHub yet.');
    const via = release.fromMirror ? t('GH-Proxy 镜像', 'GH-Proxy mirror') : 'GitHub';
    if (!release.available) {
      return via + ' · ' + t('未发现更新的正式版。', 'No newer stable release found.');
    }
    const details = release.fileLength ? 'Windows x64 · ' + formatSize(release.fileLength)
      : t('缺少可校验的安装文件，请前往 GitHub 查看。', 'No verifiable executable. Check GitHub Releases.');
    return via + ' · ' + details;
  }

  function render() {
    const available = Boolean(release?.available);
    el('update').hidden = false;
    el('update').dataset.available = String(available && !path);
    el('version').textContent = 'v' + version;
    el('action').textContent = checking ? t('检查更新中…', 'Checking…')
      : downloading ? t('下载进度', 'Downloading…')
      : path ? t('已下载新版', 'Downloaded')
      : available ? t('发现新版 ', 'Update to ') + 'v' + release.version
      : t('检查更新', 'Check updates');
    if (!dialog.open) return;
    el('versions').textContent = 'v' + version + (available ? ' → v' + release.version : '');
    source.disabled = el('recheck').disabled = checking || downloading;
    el('status').textContent = statusText();
    el('status').dataset.error = String(!release && Boolean(problem));
    el('notes').hidden = !release?.notes;
    if (release?.notes && el('notes-text').textContent !== release.notes) el('notes-text').textContent = release.notes;
    el('download').hidden = !available || !release.fileLength || downloading || Boolean(path);
    el('cancel').hidden = !downloading;
    el('cancel').disabled = !transfer;
    el('transfer').hidden = !downloading && !path && !(release && problem);
    const progress = el('progress');
    progress.hidden = !downloading;
    if (transfer) {
      progress.max = release.fileLength;
      progress.value = transfer.received;
    } else {
      progress.removeAttribute('value');
    }
    const detail = el('transfer-status');
    detail.dataset.error = String(Boolean(problem));
    detail.textContent = problem ? t('下载失败。', 'Download failed. ') + problem
      : path ? t('SHA-256 校验通过，已保存到', 'SHA-256 verified. Saved to')
      : transfer ? transfer.source + ' · ' + formatSize(transfer.received) + ' / ' + formatSize(release.fileLength)
      : t('请选择保存目录…', 'Choose a destination folder…');
    el('path').textContent = path;
    el('hint').textContent = path
      ? t('停服并退出管理器后，用下载的 EXE 替换原文件。', 'Stop the server and quit the manager, then replace the old EXE with the downloaded file.')
      : available && release.fileLength
        ? t('下载后会校验 SHA-256 并另存新版，当前程序和服务端文件保持不变。',
          'The manager verifies SHA-256 and saves a separate EXE. Your current app and server files stay in place.') : '';
  }

  async function check() {
    if (checking || downloading) return;
    checking = true;
    release = null;
    problem = path = '';
    render();
    try {
      release = await api.CheckManagerUpdate(source.value);
    } catch (error) {
      problem = errorMessage(error);
    } finally {
      checking = false;
      render();
    }
  }

  async function download() {
    if (downloading || checking || !release?.fileLength) return;
    problem = '';
    downloading = true;
    render();
    try {
      path = await api.DownloadManagerUpdate(release.version);
    } catch (error) {
      problem = errorMessage(error);
    } finally {
      downloading = false;
      transfer = null;
      render();
    }
  }

  window.runtime?.EventsOn?.('manager-download', (source, received) => {
    if (!downloading) return;
    transfer = { source, received };
    render();
  });
  el('update').addEventListener('click', () => {
    dialog.showModal();
    if (!release?.available && !checking && !problem) void check();
    else render();
  });
  el('close').addEventListener('click', () => dialog.close());
  el('releases').addEventListener('click', () => api.OpenManagerReleases());
  el('recheck').addEventListener('click', check);
  source.addEventListener('change', check);
  el('download').addEventListener('click', download);
  el('cancel').addEventListener('click', () => api.CancelManagerDownload());
  void check();
  return { render };
}
