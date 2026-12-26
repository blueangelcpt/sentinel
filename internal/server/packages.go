package server

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed scripts/install.ps1
var installPS []byte

//go:embed scripts/uninstall.ps1
var uninstallPS []byte

//go:embed scripts/install.sh
var installSH []byte

//go:embed scripts/uninstall.sh
var uninstallSH []byte

type packed struct {
	name string
	body []byte
	mode os.FileMode
}

type pack struct {
	os, folder, binary string
	extra              []packed
}

var packs = map[string]pack{
	"sentinel-agent-windows.zip":     {"windows", "windows-amd64", "sentinel-agent.exe", []packed{{"install.ps1", installPS, 0o644}, {"uninstall.ps1", uninstallPS, 0o644}}},
	"sentinel-agent-linux.zip":       {"linux", "linux-amd64", "sentinel-agent", []packed{{"install.sh", installSH, 0o755}, {"uninstall.sh", uninstallSH, 0o755}}},
	"sentinel-agent-linux-arm64.zip": {"linux", "linux-arm64", "sentinel-agent", []packed{{"install.sh", installSH, 0o755}, {"uninstall.sh", uninstallSH, 0o755}}},
}

// addresses are where agents should look for this server.
func (s *Server) addresses() []string {
	if len(s.cfg.Agents.Advertise) > 0 {
		return s.cfg.Agents.Advertise
	}
	host, port, _ := net.SplitHostPort(s.cfg.Agents.Listen)
	if ip := net.ParseIP(host); host != "" && (ip == nil || !ip.IsUnspecified()) {
		return []string{net.JoinHostPort(host, port)}
	}
	out := []string{}
	for _, ip := range lanIPs() {
		out = append(out, net.JoinHostPort(ip.String(), port))
	}
	if h, _ := os.Hostname(); h != "" {
		out = append(out, net.JoinHostPort(h, port), net.JoinHostPort(h+".local", port))
	}
	return out
}

// agentConfig is what lets a computer join by itself: where the server is, how
// to recognise it, and the key that proves the package came from here.
func (s *Server) agentConfig() []byte {
	s.mu.Lock()
	key := s.key
	s.mu.Unlock()
	b, _ := json.MarshalIndent(map[string]any{"servers": s.addresses(), "fingerprint": s.fingerprint, "key": key}, "", "  ")
	return append(b, '\n')
}

func (s *Server) getPackage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	p, ok := packs[name]
	if !ok {
		fail(w, 404, "There is no agent package for that system")
		return
	}
	bin, err := os.ReadFile(filepath.Join(s.cfg.Agents.Binaries, p.folder, p.binary))
	if err != nil {
		fail(w, 404, "This server has no agent for that system. Run ./build.sh")
		return
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range append([]packed{{p.binary, bin, 0o755}, {"sentinel-agent.json", s.agentConfig(), 0o600}}, p.extra...) {
		h := &zip.FileHeader{Name: "sentinel-agent/" + f.name, Method: zip.Deflate, Modified: time.Now()}
		h.SetMode(f.mode)
		e, err := z.CreateHeader(h)
		if err == nil {
			_, err = e.Write(f.body)
		}
		if err != nil {
			fail(w, 500, "The package could not be built")
			return
		}
	}
	z.Close()
	s.db.audit(who(r), "agent package downloaded", name)
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(buf.Bytes())
}

type step struct {
	Title   string `json:"title"`
	Command string `json:"command,omitempty"`
	Note    string `json:"note,omitempty"`
	Href    string `json:"href,omitempty"`
}

func (s *Server) postPairing(w http.ResponseWriter, r *http.Request) {
	var b struct{ OS string }
	if !decode(w, r, &b) {
		return
	}
	var steps []step
	switch b.OS {
	case "windows":
		steps = []step{
			{Title: "Download the agent and copy it to that computer", Href: "/api/v1/agent-package/sentinel-agent-windows.zip", Note: "It carries the key to this server. Do not share it outside your network."},
			{Title: "Unpack it, then open PowerShell as administrator in the sentinel-agent folder"},
			{Title: "Install", Command: `powershell -ExecutionPolicy Bypass -File .\install.ps1`, Note: "Adds two services that start with Windows, and only read and send. It also downloads and installs the PawnIO driver (pawnio.eu) for CPU temperature, board temperature and fans. To leave the driver out, for example because a game's anti-cheat system objects to it, add -NoPawnIO."},
		}
	case "linux":
		steps = []step{
			{Title: "Download the agent and copy it to that computer", Href: "/api/v1/agent-package/sentinel-agent-linux.zip", Note: "It carries the key to this server. Do not share it outside your network."},
			{Title: "Unpack and install", Command: "unzip sentinel-agent-linux.zip && sudo sh sentinel-agent/install.sh", Note: "Adds a systemd service that runs under its own restricted user."},
		}
	default:
		fail(w, http.StatusNotImplemented, "There is no agent for macOS yet")
		return
	}
	if loopback(s.cfg.Agents.Listen) {
		steps = append(steps, step{Title: "This server accepts agents from this computer only", Note: "Set agents.listen in sentinel-server.json to its network address before installing agents elsewhere, then download the package again."})
	}
	reply(w, map[string]any{"steps": steps})
}
