# PowerShell build script: OpenAPI sync -> Frontend build -> Backend tests -> Single binary packaging
param(
    [switch]$LinuxOnly
)

$ErrorActionPreference = "Stop"
$GoBin = if (Get-Command go -ErrorAction SilentlyContinue) { "go" } else { "C:\Program Files\Go\bin\go.exe" }

Write-Host "==> [1/4] Exporting OpenAPI 3.1 schema from Go Huma..." -ForegroundColor Cyan
& $GoBin run ./cmd/mingyue openapi --out web/openapi.json

Write-Host "==> [2/4] Generating TypeScript types & building Vue 3 frontend..." -ForegroundColor Cyan
npm --prefix web run gen:api
npm --prefix web run build

Write-Host "==> [3/4] Running Go & Vitest unit tests..." -ForegroundColor Cyan
npm --prefix web run test
& $GoBin test ./...

New-Item -ItemType Directory -Force -Path dist | Out-Null

if (-not $LinuxOnly) {
    Write-Host "==> [4a/4] Building Windows local binary (dist/mingyue.exe)..." -ForegroundColor Cyan
    $env:CGO_ENABLED = "0"
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    & $GoBin build -trimpath -ldflags="-s -w" -o dist/mingyue.exe ./cmd/mingyue
}

Write-Host "==> [4b/4] Cross-compiling static Linux binary (dist/mingyue-linux-amd64)..." -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "amd64"
& $GoBin build -trimpath -ldflags="-s -w" -o dist/mingyue-linux-amd64 ./cmd/mingyue

Write-Host "Build completed successfully!" -ForegroundColor Green
Get-ChildItem dist
