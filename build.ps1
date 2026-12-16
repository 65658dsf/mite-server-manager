# Author: NingMeng123
param(
    [string]$OutputDirectory = (Join-Path $PSScriptRoot 'dist'),
    [string]$Version
)

$ErrorActionPreference = 'Stop'
if (!(Get-Command wails -ErrorAction SilentlyContinue)) {
    throw 'Install the Wails v2 CLI: go install github.com/wailsapp/wails/v2/cmd/wails@v2.15.0'
}

$configPath = Join-Path $PSScriptRoot 'wails.json'
$original = [System.IO.File]::ReadAllBytes($configPath)
$config = Get-Content -LiteralPath $configPath -Encoding UTF8 -Raw | ConvertFrom-Json
if (!$Version -and (Test-Path -LiteralPath (Join-Path $PSScriptRoot '.git')) -and (Get-Command git -ErrorAction SilentlyContinue)) {
    $tag = git -C $PSScriptRoot describe --tags --abbrev=0 --always --match 'v[0-9]*.[0-9]*.[0-9]*'
    if ($tag -cmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') { $Version = $tag }
}
if (!$Version) { $Version = $config.info.productVersion }
$Version = $Version -creplace '^v', ''
if ($Version -cnotmatch '^(0|[1-9][0-9]{0,4})(\.(0|[1-9][0-9]{0,4})){2}\z' -or
    ($Version.Split('.') | Where-Object { [int]$_ -gt 65535 })) {
    throw 'Expected version vX.Y.Z with each part between 0 and 65535 and no leading zeroes.'
}

$build = (New-Item -ItemType Directory -Path (Join-Path $PSScriptRoot 'build') -Force).FullName
$windows = (New-Item -ItemType Directory -Path (Join-Path $build 'windows') -Force).FullName
$destination = (New-Item -ItemType Directory -Path $OutputDirectory -Force).FullName
$name = 'MITE-Server-Manager.exe'
$utf8 = [System.Text.UTF8Encoding]::new($false)
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'docs/images/icon.png') -Destination (Join-Path $build 'appicon.png')

# The default Windows template only supplies the numeric file version.
$info = @"
{
    "fixed": {
        "file_version": "{{.Info.ProductVersion}}.0",
        "product_version": "{{.Info.ProductVersion}}.0"
    },
    "info": {
        "0409": {
            "FileVersion": "{{.Info.ProductVersion}}",
            "ProductVersion": "{{.Info.ProductVersion}}",
            "CompanyName": "{{.Info.CompanyName}}",
            "FileDescription": "{{.Info.ProductName}}",
            "ProductName": "{{.Info.ProductName}}",
            "Comments": "{{.Info.Comments}}"
        }
    }
}
"@
[System.IO.File]::WriteAllText((Join-Path $windows 'info.json'), $info, $utf8)

Push-Location -LiteralPath $PSScriptRoot
$override = $config.info.productVersion -ne $Version
try {
    if ($override) {
        $config.info.productVersion = $Version
        [System.IO.File]::WriteAllText($configPath, ($config | ConvertTo-Json -Depth 20), $utf8)
    }
    & wails build -platform windows/amd64 -s -skipbindings -trimpath -webview2 error -ldflags "-X main.managerVersion=$Version" -o $name
    if ($LASTEXITCODE -ne 0) { throw "Desktop manager build failed ($LASTEXITCODE)." }
    $exe = Join-Path $build "bin/$name"
    $fileInfo = (Get-Item -LiteralPath $exe).VersionInfo
    $reported = (& $exe --version | Out-String).Trim()
    if ($reported -ne "v$Version" -or $fileInfo.FileVersion -ne $Version -or $fileInfo.ProductVersion -ne $Version) {
        throw "Version mismatch: app=$reported, file=$($fileInfo.FileVersion), product=$($fileInfo.ProductVersion)."
    }
    Copy-Item -LiteralPath $exe -Destination $destination
    Get-Item -LiteralPath (Join-Path $destination $name)
}
finally {
    if ($override) { [System.IO.File]::WriteAllBytes($configPath, $original) }
    Pop-Location
}
