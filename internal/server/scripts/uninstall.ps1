# Removes the Sentinel agent and its sensor helper. Run as administrator.
# The PawnIO driver stays: other programs may use it.
$ErrorActionPreference = 'Stop'
foreach ($s in 'SentinelAgent', 'SentinelSensors') {
	if (Get-Service $s -ErrorAction SilentlyContinue) {
		Stop-Service $s -Force
		& sc.exe delete $s | Out-Null
	}
}
Start-Sleep 2
foreach ($d in (Join-Path $env:ProgramFiles 'Sentinel Agent'), (Join-Path $env:ProgramData 'Sentinel Agent')) {
	if (Test-Path $d) { Remove-Item $d -Recurse -Force }
}
Write-Host 'Removed.'
