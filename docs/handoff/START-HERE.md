# Start here

1. On the Windows 11 PC, clone the repository: `git clone https://github.com/blueangelcpt/sentinel.git`
2. Open a new Claude Code session in the `sentinel` folder.
3. Paste this:

> Read CLAUDE.md and docs/handoff/WINDOWS-AGENT.md, then carry out that brief on this PC, on a branch named windows-agent. The agent code already exists but has never run on a real Windows PC: prove it, fix it, then research the missing sensors. The server and database stay on phantom, so do not install or run them here. Start with the tool check, a build, and `sentinel-agent.exe check`, and compare the results with what Windows reports. Ask me before installing anything (tools, services, drivers), before using administrator rights, before choosing a sensor driver, and before pushing. The repository is public, so keep keys and serial numbers out of it.

4. When it asks for the agent package, download it from the dashboard: Settings, Add a computer, Windows. It carries a secret key, so keep it out of the repository, shared drives and chats.
5. Afterwards, ask the Sentinel session on phantom to review and merge the branch and update the server.

Work on one PC first.
