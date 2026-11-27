package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestMockCertThenInspect(t *testing.T) {
	dir := t.TempDir()
	cert := filepath.Join(dir, "cert.pem")

	root := newRoot()
	root.SetArgs([]string{"mockcert", "--out", cert,
		"--key-out", filepath.Join(dir, "key.pem"), "--amd-out", filepath.Join(dir, "amd.pem")})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	root = newRoot()
	root.SetOut(&buf)
	root.SetArgs([]string{"inspect", "--cert", cert})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "key binding:  true") {
		t.Fatalf("unexpected output:\n%s", buf.String())
	}
}
