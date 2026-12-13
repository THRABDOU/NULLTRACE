// Package config loads non-secret, local application settings. It performs no
// network operations and does not create files or directories.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os"
	"path/filepath"
)

const maxBytes = 64 * 1024

// Config reserves settings for future logging and the local API. Phase 0 does
// not start a server or configure a logging subsystem.
type Config struct {
	ListenAddress string `json:"listen_address"`
	LogLevel      string `json:"log_level"`
}

func Defaults() Config {
	return Config{ListenAddress: "127.0.0.1:8080", LogLevel: "info"}
}

// DefaultPath follows the operating system's user configuration convention.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", errors.New("cannot determine user configuration directory")
	}
	return filepath.Join(dir, "nulltrace", "config.json"), nil
}

// Load uses DefaultPath when path is empty. Only a missing default file falls
// back to defaults; an explicitly requested file must exist and be valid.
// Errors deliberately omit paths and input content, which may contain secrets.
func Load(path string) (Config, error) {
	optional := path == ""
	if optional {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return Config{}, err
		}
	}
	f, err := os.Open(path)
	if optional && errors.Is(err, os.ErrNotExist) {
		legacy := filepath.Join(filepath.Dir(filepath.Dir(path)), "netdoctor", "config.json")
		f, err = os.Open(legacy)
	}
	if err != nil {
		if optional && errors.Is(err, os.ErrNotExist) {
			return Defaults(), nil
		}
		return Config{}, errors.New("cannot open configuration file")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return Config{}, errors.New("configuration must be a regular file")
	}
	return decode(f)
}

// decode accepts one bounded JSON object with exact, unique field names.
// Rejecting null, duplicate and unknown fields prevents silent misconfiguration.
func decode(r io.Reader) (Config, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return Config{}, errors.New("cannot read configuration")
	}
	if len(data) > maxBytes {
		return Config{}, errors.New("configuration exceeds 64 KiB")
	}
	invalid := errors.New("configuration must be one JSON object with unique supported string fields")
	d := json.NewDecoder(bytes.NewReader(data))
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return Config{}, invalid
	}
	cfg := Defaults()
	seen := make(map[string]bool)
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok || seen[key] {
			return Config{}, invalid
		}
		seen[key] = true
		value, err := d.Token()
		text, ok := value.(string)
		if err != nil || !ok {
			return Config{}, invalid
		}
		switch key {
		case "listen_address":
			cfg.ListenAddress = text
		case "log_level":
			cfg.LogLevel = text
		default:
			return Config{}, invalid
		}
	}
	if end, err := d.Token(); err != nil || end != json.Delim('}') {
		return Config{}, invalid
	}
	if _, err := d.Token(); err != io.EOF {
		return Config{}, invalid
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	addr, err := netip.ParseAddrPort(c.ListenAddress)
	if err != nil || !addr.Addr().IsLoopback() || addr.Addr().Zone() != "" || addr.Port() == 0 {
		return errors.New("listen_address must be a numeric loopback address with port 1..65535")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		return nil
	default:
		return errors.New("log_level must be debug, info, warn or error")
	}
}
