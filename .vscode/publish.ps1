param(
    [string]$Version = "v1.0.0",
    [int]$Port = 8080
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root

$env:Path = [System.Environment]::GetEnvironmentVariable('Path', 'Machine') + ';' + [System.Environment]::GetEnvironmentVariable('Path', 'User')

Write-Host "==> Build all platforms"
cmd /c ".vscode\build.bat all"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "==> Tag $Version"
git tag -a $Version -m "Shardir $Version" -f
git push ShareDir $Version -f

Write-Host "==> Create GitHub Release"
$notes = @"
Shardir $Version

- 本地文件共享，浏览器访问
- 文件名搜索
- 目录访问限制
- 跨平台二进制见附件
"@

gh release create $Version dist/* `
    --repo fmpty/Sharedir `
    --title "Shardir $Version" `
    --notes $notes

Write-Host "Done: https://github.com/fmpty/Sharedir/releases/tag/$Version"
