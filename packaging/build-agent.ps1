# Builds only the Windows agent, into build\agents\windows-amd64. Needs Go 1.27.5
# or later on the PATH. No administrator rights, no C compiler.
#   powershell -ExecutionPolicy Bypass -File packaging\build-agent.ps1 [-Version 0.3.1-dev]
param([string]$Version = '0.3.1-dev')
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
	$env:CGO_ENABLED = '0'
	$env:GOOS = 'windows'
	$env:GOARCH = 'amd64'
	$out = 'build/agents/windows-amd64/sentinel-agent.exe'
	& go build -trimpath -ldflags "-s -w -X sentinel/internal/model.Version=$Version" -o $out ./cmd/sentinel-agent
	if ($LASTEXITCODE -ne 0) { throw 'The build failed.' }
	Write-Host "Built $out, version $Version"
} finally {
	Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
	Pop-Location
}
