// Package inventory manages small local inventories and unverified discovery
// candidates. Loaded files are untrusted and revalidated before use.
package inventory

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"

	"nulltrace/internal/domain"
)

type Device struct {
	ID           string `json:"id"`
	Address      string `json:"address"`
	Port         uint16 `json:"port"`
	Vendor       string `json:"vendor"`
	TopologyName string `json:"topology_name,omitempty"`
}
type Site struct {
	Name    string   `json:"name"`
	Scopes  []string `json:"scopes"`
	Devices []Device `json:"devices"`
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)
var topologyName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
var ErrInvalid = errors.New("invalid site inventory or out-of-scope device")

func (s Site) Validate() error {
	if !identifier.MatchString(s.Name) || len(s.Devices) > 256 {
		return ErrInvalid
	}
	scope, err := domain.NewScope(s.Scopes)
	if err != nil {
		return ErrInvalid
	}
	ids, addresses := map[string]bool{}, map[string]bool{}
	for _, d := range s.Devices {
		a, e := scope.Authorize(d.Address)
		if e != nil || !identifier.MatchString(d.ID) || d.Port == 0 || (d.Vendor != "cisco-ios" && d.Vendor != "unverified") || ids[d.ID] || addresses[a.String()] || (d.TopologyName != "" && !topologyName.MatchString(d.TopologyName)) {
			return ErrInvalid
		}
		ids[d.ID], addresses[a.String()] = true, true
	}
	return nil
}
func (s *Site) Add(d Device) error {
	copySite := *s
	copySite.Devices = append(append([]Device{}, s.Devices...), d)
	if err := copySite.Validate(); err != nil {
		return err
	}
	*s = copySite
	return nil
}
func (s Site) Target(id string) (Device, domain.Scope, error) {
	if s.Validate() != nil {
		return Device{}, domain.Scope{}, ErrInvalid
	}
	scope, _ := domain.NewScope(s.Scopes)
	for _, d := range s.Devices {
		if d.ID == id {
			return d, scope, nil
		}
	}
	return Device{}, domain.Scope{}, errors.New("device is not in this site")
}
func Load(path string) (Site, error) {
	f, err := os.Open(path)
	if err != nil {
		return Site{}, errors.New("cannot open inventory")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return Site{}, ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil || len(data) > 65536 {
		return Site{}, ErrInvalid
	}
	if checkJSON(json.NewDecoder(bytes.NewReader(data)), 0) != nil {
		return Site{}, ErrInvalid
	}
	var s Site
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&s) != nil {
		return Site{}, ErrInvalid
	}
	var extra any
	if dec.Decode(&extra) != io.EOF || s.Validate() != nil {
		return Site{}, ErrInvalid
	}
	return s, nil
}

// Reject duplicate keys before typed decoding so an authorization scope cannot
// be silently replaced by a second JSON member. Bound nesting independently.
func UniqueJSON(data []byte) bool { return checkJSON(json.NewDecoder(bytes.NewReader(data)), 0) == nil }
func checkJSON(d *json.Decoder, depth int) error {
	if depth > 8 {
		return ErrInvalid
	}
	token, err := d.Token()
	if err != nil {
		return ErrInvalid
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			key, err := d.Token()
			name, ok := key.(string)
			name = strings.ToLower(name)
			if err != nil || !ok || seen[name] {
				return ErrInvalid
			}
			seen[name] = true
			if checkJSON(d, depth+1) != nil {
				return ErrInvalid
			}
		}
		end, err := d.Token()
		if err != nil || end != json.Delim('}') {
			return ErrInvalid
		}
	case '[':
		for d.More() {
			if checkJSON(d, depth+1) != nil {
				return ErrInvalid
			}
		}
		end, err := d.Token()
		if err != nil || end != json.Delim(']') {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return nil
}

// SaveNew never overwrites an existing inventory. Device edits write a new file
// so a failed write cannot destroy the prior site definition on either OS.
func SaveNew(path string, s Site) error {
	if err := s.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return ErrInvalid
	}
	if len(data) > 65535 {
		return ErrInvalid
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("cannot create inventory; choose a new output file")
	}
	_, writeErr := f.Write(append(data, '\n'))
	syncErr := f.Sync()
	closeErr := f.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		return errors.New("inventory write failed; output may be incomplete")
	}
	return nil
}
