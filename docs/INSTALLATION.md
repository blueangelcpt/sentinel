# Installing

## Server (Linux)

```sh
./build.sh
packaging/install-server.sh ~/sentinel-server 192.168.1.10
```

This installs a service of your own user; no root is needed. Leave the address out to keep everything on that one computer. The script prints a setup code. Open `https://192.168.1.10:8420`, accept the self-signed certificate once, and create the administrator with that code.

If a firewall is on, allow ports 8420 (dashboard) and 8421 (agents) from the local network only. With ufw:

```sh
sudo ufw allow from 192.168.1.0/24 to any port 8420,8421 proto tcp
```

Settings are in `sentinel-server.json`:

| Setting | Meaning |
| --- | --- |
| `dataDir` | Database, certificate and key. Back up this folder with the server stopped |
| `dashboard.listen` | Plain HTTP on loopback, HTTPS on any other address |
| `agents.listen` | Where agents report, always TLS |
| `agents.advertise` | Addresses written into agent packages, if the automatic ones are wrong |

Forgotten password: stop the server, run `sentinel-server -config … reset-admin`, start it again and use the new setup code.

## Computers

Dashboard, Settings, Add a computer. Download the package for that system, copy it over, and run its installer. The computer appears by itself. Windows needs an administrator PowerShell; Linux needs root.

Disk health and SATA temperatures on Linux need `smartctl`: `sudo apt install --no-install-recommends smartmontools`. To update an agent, run `install.sh` from a newer package.

Board temperature and fan speeds on Linux need the kernel driver for the board's sensor chip. For Nuvoton chips: `sudo modprobe nct6775`, and to keep it after a restart, the word `nct6775` in `/etc/modules-load.d/nct6775.conf`.

CPU and board temperatures, CPU power and fan speeds on Windows need the PawnIO driver from [pawnio.eu](https://pawnio.eu). `install.ps1` downloads and installs it, or updates an older one, and adds the service `SentinelSensors`. For a computer without internet access, put `PawnIO_setup.exe` 2.2.0 next to the script. Some games' anti-cheat systems are reported to object to the driver; `install.ps1 -NoPawnIO` leaves it out, and everything else still works. Uninstalling the agent leaves PawnIO in place, as other programs may use it.

`sentinel-agent check` prints what the agent can read on a computer, without contacting any server.

Each package has an uninstall script. Removing a computer in the dashboard also deletes its history; if its agent keeps running, it must then be approved to come back.
