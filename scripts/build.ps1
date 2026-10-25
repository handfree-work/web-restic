param()

$ErrorActionPreference = 'Stop'

$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$frontendDir = Join-Path $root 'front'
$distDir = Join-Path $frontendDir 'dist'
$publicDir = Join-Path $root 'backend/static/public'
$buildDir = Join-Path $root 'build'
$expectedBuildDir = [System.IO.Path]::GetFullPath((Join-Path $root 'build'))
if ([System.IO.Path]::GetFullPath($buildDir) -ne $expectedBuildDir -or $expectedBuildDir -eq $root) {
	throw "构建目录校验失败：$buildDir"
}

Write-Host '构建前端...'
Push-Location $frontendDir
try { pnpm run build } finally { Pop-Location }
if ($LASTEXITCODE -ne 0) { throw '前端构建失败。' }
if (-not (Test-Path (Join-Path $distDir 'index.html'))) { throw '前端构建未生成 dist/index.html。' }

if (-not (Test-Path $publicDir)) { New-Item -ItemType Directory -Path $publicDir -Force | Out-Null }
Get-ChildItem -LiteralPath $publicDir -Force | Remove-Item -Recurse -Force
Copy-Item -Path (Join-Path $distDir '*') -Destination $publicDir -Recurse -Force

$versionSource = Get-Content -Raw -Encoding UTF8 (Join-Path $root 'backend/internal/version/version.go')
if ($versionSource -notmatch 'const Value = "(?<version>[^\"]+)"') { throw '无法读取后端版本号。' }
$version = $Matches.version

if (Test-Path $buildDir) { Remove-Item -LiteralPath $buildDir -Recurse -Force }
New-Item -ItemType Directory -Path $buildDir -Force | Out-Null

$targets = @(
	[pscustomobject]@{ Name = 'windows-amd64'; GOOS = 'windows'; GOARCH = 'amd64'; GOARM = ''; Binary = 'octoback.exe' },
	[pscustomobject]@{ Name = 'linux-amd64'; GOOS = 'linux'; GOARCH = 'amd64'; GOARM = ''; Binary = 'octoback' },
	[pscustomobject]@{ Name = 'linux-arm64'; GOOS = 'linux'; GOARCH = 'arm64'; GOARM = ''; Binary = 'octoback' },
	[pscustomobject]@{ Name = 'linux-armv7'; GOOS = 'linux'; GOARCH = 'arm'; GOARM = '7'; Binary = 'octoback' }
)
$backendDir = Join-Path $root 'backend'
foreach ($target in $targets) {
	$platformDir = Join-Path $buildDir $target.Name
	New-Item -ItemType Directory -Path $platformDir -Force | Out-Null
	$env:CGO_ENABLED = '0'
	$env:GOOS = $target.GOOS
	$env:GOARCH = $target.GOARCH
	if ($target.GOARM) { $env:GOARM = $target.GOARM } else { Remove-Item Env:GOARM -ErrorAction SilentlyContinue }
	Write-Host "构建后端：$($target.Name)"
	Push-Location $backendDir
	try { go build -trimpath -o (Join-Path $platformDir $target.Binary) . } finally { Pop-Location }
	if ($LASTEXITCODE -ne 0) { throw "后端构建失败：$($target.Name)" }

	Copy-Item -Path (Join-Path $backendDir 'etc') -Destination $platformDir -Recurse -Force
	$toolsDir = Join-Path $backendDir 'tools'
	if (Test-Path $toolsDir) { Copy-Item -Path $toolsDir -Destination $platformDir -Recurse -Force }
	$archivePath = Join-Path $buildDir "OctoBack-v$version-$($target.Name).zip"
	Compress-Archive -Path (Join-Path $platformDir '*') -DestinationPath $archivePath -CompressionLevel Optimal
}

Write-Host "构建完成，发布包位于：$buildDir"
