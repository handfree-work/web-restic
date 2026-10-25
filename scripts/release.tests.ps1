. $PSScriptRoot/release.ps1

function Assert-Equal($Expected, $Actual, [string]$Name) {
	if ($Expected -ne $Actual) { throw "$Name：期望 '$Expected'，实际 '$Actual'。" }
}

Assert-Equal 'minor' (Get-ReleaseBump @('fix: 修复问题', 'feat(api): 新增接口')) 'feat 优先级'
Assert-Equal 'patch' (Get-ReleaseBump @('perf: 优化构建', 'fix: 修复问题')) 'perf/fix 升级类型'
Assert-Equal $null (Get-ReleaseBump @('docs: 更新文档', 'chore: 调整脚本')) '忽略非发布类型'
Assert-Equal '2.5.0' (Get-NextVersion '2.4.9' 'minor') '次版本升级'
Assert-Equal '2.4.10' (Get-NextVersion '2.4.9' 'patch') '修订版本升级'

$changelog = New-ChangelogSection '2.4.10' @("abc123`tfeat(ui): 新增页面", "def456`tfix: 修复异常", "987abc`tdocs: 更新文档")
if (-not $changelog.Contains('### 功能') -or -not $changelog.Contains('新增页面') -or -not $changelog.Contains('### 修复') -or $changelog.Contains('更新文档')) {
	throw 'changelog 应按 feat/perf/fix 分类并忽略其他类型。'
}
Write-Host '发布版本逻辑测试通过。'
