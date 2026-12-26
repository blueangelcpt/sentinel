# Installs the Sentinel agent as a Windows service, and its sensor helper if the
# PawnIO driver is there. Run as administrator. Run it again to update.
$ErrorActionPreference = 'Stop'
$me = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $me.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
	throw 'Open PowerShell with "Run as administrator" and try again.'
}
$app = Join-Path $env:ProgramFiles 'Sentinel Agent'
$data = Join-Path $env:ProgramData 'Sentinel Agent'
$exe = Join-Path $app 'sentinel-agent.exe'

foreach ($s in 'SentinelAgent', 'SentinelSensors') {
	if (Get-Service $s -ErrorAction SilentlyContinue) {
		Stop-Service $s -Force
		& sc.exe delete $s | Out-Null
		for ($i = 0; $i -lt 20 -and (Get-Service $s -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 500 }
	}
}
New-Item -ItemType Directory -Force $app, $data | Out-Null
# The data folder holds this computer's credentials: SYSTEM, administrators and the service only.
& icacls.exe $data /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-19:(OI)(CI)M' | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'The data folder could not be protected.' }
Copy-Item (Join-Path $PSScriptRoot 'sentinel-agent.exe') $exe -Force
Copy-Item (Join-Path $PSScriptRoot 'sentinel-agent.json') (Join-Path $data 'sentinel-agent.json') -Force
Unblock-File $exe

if (Get-Service PawnIO -ErrorAction SilentlyContinue) {
	# The driver answers only SYSTEM and administrators. This service uses it for
	# the agent, which has no such rights, and gives up all privileges it can.
	New-Service -Name SentinelSensors -DisplayName 'Sentinel Sensors' -StartupType Automatic `
		-Description 'Reads CPU, board and fan sensors for the Sentinel agent. Read-only.' `
		-BinaryPathName ('"{0}" sensors' -f $exe) | Out-Null
	& sc.exe privs SentinelSensors SeChangeNotifyPrivilege | Out-Null
	if ($LASTEXITCODE -ne 0) { throw 'The sensor helper could not be restricted.' }
	& sc.exe failure SentinelSensors reset= 86400 actions= restart/5000/restart/30000/restart/60000 | Out-Null
	Start-Service SentinelSensors
} else {
	Write-Host 'CPU temperature, board temperature and fans need the PawnIO driver (pawnio.eu). To add them, install it and run this again.'
}

New-Service -Name SentinelAgent -DisplayName 'Sentinel Agent' -StartupType Automatic `
	-Description 'Reads hardware sensors and sends them to your Sentinel server. Read-only.' `
	-BinaryPathName ('"{0}" run -dir "{1}"' -f $exe, $data) | Out-Null
# LocalService has few rights on this computer.
& sc.exe config SentinelAgent obj= 'NT AUTHORITY\LocalService' password= '""' | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'The service account could not be set.' }
& sc.exe failure SentinelAgent reset= 86400 actions= restart/5000/restart/30000/restart/60000 | Out-Null
Start-Service SentinelAgent
Start-Sleep 3
Get-Service SentinelAgent, SentinelSensors -ErrorAction SilentlyContinue
Write-Host 'Installed. This computer should appear on the dashboard within a few seconds.'
Write-Host "Log: $data\agent.log"
