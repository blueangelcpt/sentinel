# Installs the Sentinel agent as a Windows service, with its sensor helper and the
# PawnIO driver that one needs. Run as administrator. Run it again to update.
#
# -NoPawnIO  Do not install or update PawnIO, for example because a game's
#            anti-cheat system objects to it. If it is there already, it is used.
param([switch]$NoPawnIO)
$ErrorActionPreference = 'Stop'
$me = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $me.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
	throw 'Open PowerShell with "Run as administrator" and try again.'
}
$app = Join-Path $env:ProgramFiles 'Sentinel Agent'
$data = Join-Path $env:ProgramData 'Sentinel Agent'
$exe = Join-Path $app 'sentinel-agent.exe'

# The PawnIO release this agent was made for, from its author. The checksum makes
# sure that nothing else is ever run.
$pawnVersion = [version]'2.2.0.0'
$pawnUrl = 'https://github.com/namazso/PawnIO.Setup/releases/download/2.2.0/PawnIO_setup.exe'
$pawnHash = '1F519A22E47187F70A1379A48CA604981C4FCF694F4E65B734AAA74A9FBA3032'

function Get-PawnIOVersion {
	$key = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\PawnIO'
	$v = (Get-ItemProperty $key -ErrorAction SilentlyContinue).DisplayVersion -as [version]
	if ($v -and (Get-Service PawnIO -ErrorAction SilentlyContinue)) { $v }
}

# Puts the checked PawnIO installer in a folder. A copy next to this script is
# used if there is one, for computers without internet access.
function Save-PawnIOSetup($folder) {
	$file = Join-Path $folder 'PawnIO_setup.exe'
	$own = Join-Path $PSScriptRoot 'PawnIO_setup.exe'
	if (Test-Path $own) {
		Copy-Item $own $file -Force
	} else {
		[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
		$ProgressPreference = 'SilentlyContinue'
		Invoke-WebRequest $pawnUrl -OutFile $file -UseBasicParsing
	}
	if ((Get-FileHash $file -Algorithm SHA256).Hash -ne $pawnHash) {
		Remove-Item $file -Force
		throw 'the PawnIO installer is not the expected file, so it was not run'
	}
	$file
}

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

# Without PawnIO everything else still works, so a problem here is only reported.
$restart = $false
$pawn = Get-PawnIOVersion
if (-not $NoPawnIO -and (-not $pawn -or $pawn -lt $pawnVersion)) {
	$setup = $null
	try {
		if ($pawn) { Write-Host "Updating the PawnIO driver from $pawn to $pawnVersion (pawnio.eu)." }
		else { Write-Host "Installing the PawnIO driver $pawnVersion (pawnio.eu), for CPU temperature, board temperature and fans." }
		$setup = Save-PawnIOSetup $app # a folder only administrators can change
		$p = Start-Process $setup -ArgumentList '-install', '-silent' -Wait -PassThru
		if ($p.ExitCode -eq 3010) { $restart = $true }
		elseif ($p.ExitCode -ne 0) { throw "its installer ended with error $($p.ExitCode)" }
	} catch {
		Write-Warning "PawnIO was not installed: $($_.Exception.Message). You can install it yourself from pawnio.eu and run this again."
	} finally {
		if ($setup) { Remove-Item $setup -Force -ErrorAction SilentlyContinue }
	}
}

if (Get-Service PawnIO -ErrorAction SilentlyContinue) {
	# The driver answers only SYSTEM and administrators. This service uses it for
	# the agent, which has no such rights, and gives up all privileges it can.
	New-Service -Name SentinelSensors -DisplayName 'Sentinel Sensors' -StartupType Automatic `
		-Description 'Reads CPU, board and fan sensors for the Sentinel agent. Read-only.' `
		-BinaryPathName ('"{0}" sensors' -f $exe) | Out-Null
	& sc.exe privs SentinelSensors SeChangeNotifyPrivilege | Out-Null
	if ($LASTEXITCODE -ne 0) { throw 'The sensor helper could not be restricted.' }
	& sc.exe failure SentinelSensors reset= 86400 actions= restart/5000/restart/30000/restart/60000 | Out-Null
	if (-not $restart) { Start-Service SentinelSensors }
} else {
	Write-Host 'CPU temperature, board temperature and fans are left out, because they need the PawnIO driver.'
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
if ($restart) { Write-Host 'Restart Windows to finish installing PawnIO. CPU temperature, board temperature and fans follow after that.' }
Write-Host "Log: $data\agent.log"
