package collect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirmwareTable(t *testing.T) {
	creds, path := t.TempDir(), filepath.Join(t.TempDir(), "DMI")
	os.WriteFile(path, []byte("table"), 0o600)
	for _, c := range []struct{ dir, want string }{{"", "table"}, {creds, "table"}} {
		t.Setenv("CREDENTIALS_DIRECTORY", c.dir)
		if b, err := firmwareTable(path); err != nil || string(b) != c.want {
			t.Errorf("without a copy: %q, %v", b, err)
		}
	}
	os.WriteFile(filepath.Join(creds, "dmi"), []byte("copy"), 0o600)
	if b, err := firmwareTable(path); err != nil || string(b) != "copy" {
		t.Errorf("with a copy: %q, %v", b, err)
	}
}
