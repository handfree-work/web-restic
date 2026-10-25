param()

$ErrorActionPreference = 'Stop'

function Get-ReleaseBump([string[]]$Subjects) {
	if ($Subjects | Where-Object { $_ -match '^feat(?:\([^)]*\))?!?:' }) {
		return 'minor'
	}
	if ($Subjects | Where-Object { $_ -match '^(?:perf|fix)(?:\([^)]*\))?!?:' }) {
		return 'patch'
	}
	return $null
}

function Get-NextVersion([string]$CurrentVersion, [string]$Bump) {
	if ($CurrentVersion -notmatch '^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$') {
		throw "版本号格式无效：$CurrentVersion"
	}
	$major = [int]$Matches[1]
	$minor = [int]$Matches[2]
	$patch = [int]$Matches[3]
	switch ($Bump) {
		'minor' { return "$major.$($minor + 1).0" }
		'patch' { return "$major.$minor.$($patch + 1)" }
		default { throw "不支持的版本升级类型：$Bump" }
	}
}

function New-ChangelogSection([string]$Version, [string[]]$Commits) {
	$features = [System.Collections.Generic.List[string]]::new()
	$changes = [System.Collections.Generic.List[string]]::new()
	$fixes = [System.Collections.Generic.List[string]]::new()
	foreach ($commit in $Commits) {
		if ($commit -notmatch '^([^\t]+)\t(.+)$') { continue }
		$hash = $Matches[1]
		$subject = $Matches[2]
		if ($subject -notmatch '^(?<type>feat|perf|fix)(?:\([^)]*\))?!?:\s*(?<description>.+)$') { continue }
		$entry = "- $($Matches.description) ($hash)"
		switch ($Matches.type) {
			'feat' { $features.Add($entry) }
			'perf' { $changes.Add($entry) }
			'fix' { $fixes.Add($entry) }
		}
	}
	$section = [System.Collections.Generic.List[string]]::new()
	$section.Add("## v$Version - $(Get-Date -Format 'yyyy-MM-dd')")
	if ($features.Count -gt 0) {
		$section.Add('### 功能')
		$section.AddRange($features)
	}
	if ($changes.Count -gt 0) {
		$section.Add('### 性能与改进')
		$section.AddRange($changes)
	}
	if ($fixes.Count -gt 0) {
		$section.Add('### 修复')
		$section.AddRange($fixes)
	}
	return ($section -join "`n")
}

function Invoke-Release {
	$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
	$dirty = git -C $root status --porcelain
	if ($LASTEXITCODE -ne 0) { throw '读取 Git 工作区状态失败' }
	if ($dirty) { throw '发布前请先提交或清理工作区变更，避免发布未提交代码。' }

	Write-Host '运行后端单元测试...'
	Push-Location (Join-Path $root 'backend')
	try { go test ./... } finally { Pop-Location }
	if ($LASTEXITCODE -ne 0) { throw '后端单元测试失败，已取消发布。' }

	Write-Host '运行前端单元测试...'
	Push-Location (Join-Path $root 'front')
	try { pnpm exec vitest run } finally { Pop-Location }
	if ($LASTEXITCODE -ne 0) { throw '前端单元测试失败，已取消发布。' }

	$versionFile = Join-Path $root 'backend/internal/version/version.go'
	$versionSource = [System.IO.File]::ReadAllText($versionFile, [System.Text.Encoding]::UTF8)
	if ($versionSource -notmatch 'const Value = "(?<version>[^\"]+)"') { throw '无法从 backend/internal/version/version.go 读取版本号。' }
	$currentVersion = $Matches.version
	$baseline = git -C $root log -1 --format=%H -G'const Value = "[^"]+"' -- backend/internal/version/version.go
	if ($LASTEXITCODE -ne 0 -or -not $baseline) { throw '无法确定当前版本对应的 Git 历史边界。' }
	$commits = @(git -C $root log --reverse --format='%h%x09%s' "$baseline..HEAD")
	if ($LASTEXITCODE -ne 0) { throw '读取版本以来的提交记录失败。' }
	$bump = Get-ReleaseBump $commits
	if (-not $bump) { throw '版本以来没有 feat、perf 或 fix 提交，无需发布。' }
	$nextVersion = Get-NextVersion $currentVersion $bump

	Write-Host "当前版本：$currentVersion"
	Write-Host "提交类型：$bump"
	Write-Host "即将升级到：$nextVersion"
	$confirmation = Read-Host '确认生成该版本并提交、推送？输入 Y 继续'
	if ($confirmation -cne 'Y') {
		Write-Host '已取消，文件未修改。'
		return
	}

	$changelogPath = Join-Path $root 'CHANGELOG.md'
	$section = New-ChangelogSection $nextVersion $commits
	if (-not $section) { throw '没有可写入 changelog 的 feat、perf 或 fix 提交。' }
	$existing = ''
	if (Test-Path $changelogPath) { $existing = [System.IO.File]::ReadAllText($changelogPath, [System.Text.Encoding]::UTF8) }
	if (-not $existing) { $existing = "# Changelog`n`n" }
	if (-not $existing.EndsWith("`n")) { $existing += "`n" }
	$changelog = $existing.Insert($existing.IndexOf("`n") + 1, "`n$section`n")
	[System.IO.File]::WriteAllText($changelogPath, $changelog, [System.Text.UTF8Encoding]::new($false))

	$versionSource = [regex]::Replace($versionSource, 'const Value = "[^\"]+"', "const Value = `"$nextVersion`"", 1)
	[System.IO.File]::WriteAllText($versionFile, $versionSource, [System.Text.UTF8Encoding]::new($false))
	$packagePath = Join-Path $root 'front/package.json'
	$packageJson = [System.IO.File]::ReadAllText($packagePath, [System.Text.Encoding]::UTF8)
	$packageJson = [regex]::Replace($packageJson, '(?m)^(\s*"version"\s*:\s*)"[^"]+"', "`$1`"$nextVersion`"", 1)
	[System.IO.File]::WriteAllText($packagePath, $packageJson, [System.Text.UTF8Encoding]::new($false))

	git -C $root add -- backend/internal/version/version.go front/package.json CHANGELOG.md
	if ($LASTEXITCODE -ne 0) { throw '暂存发布文件失败。' }
	git -C $root commit -m "chore(release): v$nextVersion"
	if ($LASTEXITCODE -ne 0) { throw '创建发布提交失败。' }
	git -C $root push origin HEAD
	if ($LASTEXITCODE -ne 0) { throw '发布提交已创建，但推送失败；请检查远程状态后重试推送。' }
	Write-Host "发布 v$nextVersion 已提交并推送。"
}

if ($MyInvocation.InvocationName -ne '.') { Invoke-Release }
