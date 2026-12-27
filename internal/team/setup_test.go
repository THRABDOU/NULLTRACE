package team

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCertificateRequest(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "team")
	file := filepath.Join(dir, "team-key.pem")
	var first []byte
	for _, address := range []string{"192.168.1.2", "10.0.0.1"} {
		ip := net.ParseIP(address)
		req, err := requestCertificate(dir, file, ip)
		if err != nil {
			t.Fatal(err)
		}
		block, rest := pem.Decode([]byte(req))
		if block == nil || block.Type != "CERTIFICATE REQUEST" || len(rest) != 0 {
			t.Fatal("expected only a public request")
		}
		csr, err := x509.ParseCertificateRequest(block.Bytes)
		if err != nil || csr.CheckSignature() != nil || len(csr.IPAddresses) != 1 || !ip.Equal(csr.IPAddresses[0]) {
			t.Fatal("invalid request")
		}
		data, err := os.ReadFile(file)
		if err != nil || !privateFile(file) || (first != nil && !bytes.Equal(first, data)) {
			t.Fatal("key changed or exposed")
		}
		first = data
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(file, 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := requestCertificate(dir, file, net.ParseIP("10.0.0.1")); err == nil {
			t.Fatal("accepted exposed key")
		}
	}
}

func TestSetupDoesNotShare(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	m := new(Manager)
	state, err := m.Apply(Command{Action: "setup"})
	if err != nil || state.Setup == nil || m.current != nil {
		t.Fatal("setup should only list addresses")
	}
	for _, ip := range []string{"127.0.0.1", "203.0.113.1", "0.0.0.0"} {
		if _, err := m.Apply(Command{Action: "request-certificate", IP: ip}); err != ErrInvalid {
			t.Fatal("invalid address accepted")
		}
	}
	if _, err := os.Stat(state.Setup.Directory); !os.IsNotExist(err) {
		t.Fatal("unexpected files")
	}
	m.current = &room{}
	if _, err := m.setup(Command{Action: "setup"}); err != ErrConflict {
		t.Fatal("changed active session")
	}
}
