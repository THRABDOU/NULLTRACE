// Package gns3 reads only the operator-configured controller's project inventory.
package gns3

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Controller struct {
	base, auth string
	client     *http.Client
}
type Project struct {
	ID     string `json:"project_id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}
type Node struct {
	ID     string `json:"node_id"`
	Name   string `json:"name"`
	Kind   string `json:"node_type"`
	Status string `json:"status,omitempty"`
	X      *int   `json:"x,omitempty"`
	Y      *int   `json:"y,omitempty"`
}
type Endpoint struct {
	ID      string `json:"node_id"`
	Adapter *int   `json:"adapter_number"`
	Port    *int   `json:"port_number"`
	Label   struct {
		Text string `json:"text"`
	} `json:"label"`
}
type Link struct {
	ID      string     `json:"link_id"`
	Nodes   []Endpoint `json:"nodes"`
	Suspend bool       `json:"suspend"`
}
type Topology struct {
	Nodes []Node `json:"nodes"`
	Links []Link `json:"links"`
}

var ErrAccess = errors.New("controller refused access")
var ErrRead = errors.New("controller unavailable or invalid response")
var projectID = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$")

func New(base, auth string) (*Controller, error) {
	if base == "" && auth == "" {
		return nil, nil
	}
	u, err := url.Parse(strings.TrimSuffix(base, "/"))
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || (u.Path != "/v2" && u.Path != "/v3") {
		return nil, errors.New("set NULLTRACE_GNS3_URL to an origin ending in /v2 or /v3")
	}
	addr, _ := netip.ParseAddr(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && addr.IsLoopback() && addr.Zone() == "") {
		return nil, errors.New("use HTTPS for remote GNS3 or HTTP on a numeric loopback address")
	}
	if auth != "" && (len(auth) > 4096 || strings.ContainsAny(auth, "\r\n") || !(strings.HasPrefix(auth, "Basic ") || strings.HasPrefix(auth, "Bearer "))) {
		return nil, errors.New("invalid GNS3 authorization setting")
	}
	return &Controller{base: u.String(), auth: auth, client: &http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{MaxResponseHeaderBytes: 32768, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (c *Controller) get(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return ErrRead
	}
	req.Header.Set("Accept", "application/json")
	if c.auth != "" {
		req.Header.Set("Authorization", c.auth)
	}
	res, err := c.client.Do(req)
	if err != nil {
		return ErrRead
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return ErrAccess
	}
	if res.StatusCode != 200 {
		return ErrRead
	}
	const max = 4 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil || len(b) > max || json.Unmarshal(b, dst) != nil {
		return ErrRead
	}
	return nil
}
func (c *Controller) Projects(ctx context.Context) ([]Project, error) {
	var items []Project
	if err := c.get(ctx, "/projects", &items); err != nil {
		return nil, err
	}
	if items == nil || len(items) > 512 {
		return nil, ErrRead
	}
	for _, p := range items {
		if !projectID.MatchString(p.ID) || len(p.Name) > 256 || len(p.Status) > 32 {
			return nil, ErrRead
		}
	}
	return items, nil
}
func (c *Controller) Topology(ctx context.Context, id string) (Topology, error) {
	var t Topology
	if !projectID.MatchString(id) {
		return t, ErrRead
	}
	path := "/projects/" + id
	if err := c.get(ctx, path+"/nodes", &t.Nodes); err != nil {
		return Topology{}, err
	}
	if err := c.get(ctx, path+"/links", &t.Links); err != nil {
		return Topology{}, err
	}
	if t.Nodes == nil || t.Links == nil || len(t.Nodes) > 256 || len(t.Links) > 512 {
		return Topology{}, ErrRead
	}
	return t, nil
}
