package collect

import "testing"

func TestNvidiaLines(t *testing.T) {
	g, v, ok := parseNvidia("0, NVIDIA GeForce GT 730, 470.256.02, 973, [N/A], 44, 192, [N/A], [N/A], [N/A]")
	if !ok || g.Short != "GT 730" || *g.VRAMBytes != 973<<20 || v["temp"] != 44 || len(v) != 2 {
		t.Fatal(g, v, ok)
	}
	g, v, ok = parseNvidia("1, NVIDIA RTX 3070, 566.36, 8192, 0, 40, 1000, 210, 405, 24.5, 0, 3")
	if u, has := v["util"]; !ok || g.ID != "gpu.1" || !has || u != 0 || v["dec"] != 3 {
		t.Fatal(g, v, ok)
	}
	if _, _, ok := parseNvidia("NVIDIA-SMI has failed"); ok {
		t.Fatal("an error message is not a reading")
	}
}

func TestMounts(t *testing.T) {
	m := parseMountinfo("36 35 8:1 / /mnt/My\\040Disk rw,noatime shared:1 - ext4 /dev/sda1 rw\n40 1 0:50 / /pool rw - fuse.mergerfs a:b rw\ngarbage")
	if len(m) != 2 || m[0].path != "/mnt/My Disk" || m[0].source != "/dev/sda1" || m[1].fs != "fuse.mergerfs" {
		t.Fatal(m)
	}
	if b := mergerBranches("/mnt/a=RW:/mnt/b=NC,50G"); len(b) != 2 || b[1] != "/mnt/b" {
		t.Fatal(b)
	}
	if c := cpuList("0-3,8"); len(c) != 5 || !c[8] || c[4] {
		t.Fatal(c)
	}
}

func TestIntelName(t *testing.T) {
	if n := intelName("V:1\nE:ID_MODEL_FROM_DATABASE=Battlemage G21 [Arc Pro B60]\n", "discrete"); n != "Intel Arc Pro B60" {
		t.Fatal(n)
	}
	if n := intelName("E:ID_MODEL_FROM_DATABASE=Xeon E3-1200 v3/4th Gen Core Processor Integrated Graphics Controller", "integrated"); n != "Intel integrated graphics" {
		t.Fatal(n)
	}
}
