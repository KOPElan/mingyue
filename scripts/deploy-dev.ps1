# One-click cross-compile & deploy helper for internal Ubuntu dev server (default: 192.168.100.200)
param(
    [string]$ServerHost = "192.168.100.200",
    [Parameter(Mandatory = $true)]
    [string]$User,
    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"

if (-not $SkipBuild) {
    & "$PSScriptRoot\build.ps1" -LinuxOnly
}

$BinPath = Join-Path (Split-Path $PSScriptRoot -Parent) "dist\mingyue-linux-amd64"
if (-not (Test-Path $BinPath)) {
    throw "Linux binary not found at $BinPath"
}

Write-Host "==> Uploading single binary to ${User}@${ServerHost}:~/mingyue ..." -ForegroundColor Cyan
scp $BinPath "${User}@${ServerHost}:~/mingyue.new"

Write-Host "==> Marking executable and checking doctor status on ${ServerHost} ..." -ForegroundColor Cyan
ssh -t "${User}@${ServerHost}" "chmod +x ~/mingyue.new && mv ~/mingyue.new ~/mingyue && ~/mingyue version && ~/mingyue doctor"

Write-Host ""
Write-Host "Uploaded to ${User}@${ServerHost}:~/mingyue" -ForegroundColor Green
Write-Host "To install/upgrade systemd dual-process services on ${ServerHost}, run:" -ForegroundColor Yellow
Write-Host "  ssh -t ${User}@${ServerHost} 'sudo ~/mingyue install'"
