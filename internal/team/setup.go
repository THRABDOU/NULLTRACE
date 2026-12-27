package team

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

// Setup is returned only to the operator. No client-provided filesystem
// paths, certificate bytes or private keys are accepted over HTTP.
type Setup struct {
	Addresses []string `json:"addresses"`
	Directory string   `json:"directory"`
	Issue     string   `json:"issue,omitempty"`
	Request   string   `json:"request,omitempty"`
}

func privateInterfaces() map[string]netip.Prefix {
	result := map[string]netip.Prefix{}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		p, err := netip.ParsePrefix(a.String())
		if err == nil && p.Addr().Is4() && p.Addr().IsPrivate() {
			result[p.Addr().String()] = p.Masked()
		}
	}
	return result
}

func regularFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() <= 65536
}

func privateFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() <= 65536 &&
		(runtime.GOOS == "windows" || info.Mode().Perm()&0077 == 0)
}

func requestCertificate(dir, keyFile string, ip net.IP) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return "", ErrUnavailable
	}
	var key *ecdsa.PrivateKey
	if _, err = os.Lstat(keyFile); errors.Is(err, os.ErrNotExist) {
		key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return "", err
		}
		der, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return "", err
		}
		file, err := os.OpenFile(keyFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		err = pem.Encode(file, &pem.Block{Type: "PRIVATE KEY", Bytes: der})
		if closeErr := file.Close(); err != nil || closeErr != nil {
			return "", ErrUnavailable
		}
	} else {
		if !privateFile(keyFile) {
			return "", ErrUnavailable
		}
		raw, err := os.ReadFile(keyFile)
		if err != nil {
			return "", err
		}
		block, _ := pem.Decode(raw)
		if block == nil {
			return "", ErrUnavailable
		}
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return "", err
		}
		var ok bool
		key, ok = parsed.(*ecdsa.PrivateKey)
		if !ok {
			return "", ErrUnavailable
		}
	}
	csr, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{
		Subject: pkix.Name{CommonName: ip.String()}, IPAddresses: []net.IP{ip},
	}, key)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csr})), nil
}

func (m *Manager) setup(cmd Command) (State, error) {
	if m.current != nil || cmd.Session != "" {
		return State{}, ErrConflict
	}
	config, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(config) {
		return State{}, ErrUnavailable
	}
	dir := filepath.Join(config, "nulltrace", "team")
	options := &Setup{Addresses: []string{}, Directory: dir}
	interfaces := privateInterfaces()
	for ip := range interfaces {
		options.Addresses = append(options.Addresses, ip)
	}
	sort.Strings(options.Addresses)
	result := m.state()
	result.Setup = options
	if cmd.Action == "setup" {
		return result, nil
	}
	subnet, ok := interfaces[cmd.IP]
	if !ok {
		return State{}, ErrInvalid
	}
	key := filepath.Join(dir, "team-key.pem")
	if cmd.Action == "request-certificate" {
		options.Request, err = requestCertificate(dir, key, net.ParseIP(cmd.IP))
		if err != nil {
			options.Issue = "key"
		}
		return result, nil
	}
	if cmd.Port < 1024 {
		return State{}, ErrInvalid
	}
	addr := netip.AddrPortFrom(netip.MustParseAddr(cmd.IP), cmd.Port).String()
	cert := filepath.Join(dir, "team-chain.pem")
	candidate := Manager{address: addr, certFile: cert, keyFile: key}
	if !privateFile(key) {
		options.Issue = "key"
		return result, nil
	}
	if !regularFile(cert) {
		options.Issue = "missing"
		return result, nil
	}
	if _, err = candidate.certificate(); err != nil {
		options.Issue = "certificate"
		return result, nil
	}
	m.managed = true
	m.address, m.subnet, m.certFile, m.keyFile = addr, subnet, cert, key
	return m.state(), nil
}
