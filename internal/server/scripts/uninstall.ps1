# Removes the Sentinel agent. Run as administrator.
$ErrorActionPreference = 'Stop'
if (Get-Service SentinelAgent -ErrorAction SilentlyContinue) {
	Stop-Service SentinelAgent -Force
	& sc.exe delete SentinelAgent | Out-Null
}
Start-Sleep 2
foreach ($d in (Join-Path $env:ProgramFiles 'Sentinel Agent'), (Join-Path $env:ProgramData 'Sentinel Agent')) {
	if (Test-Path $d) { Remove-Item $d -Recurse -Force }
}
Write-Host 'Removed.'
