package gns3

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const id = "aaaaaaaa-1234-4567-89ab-0123456789ab"

func TestReadOnly(t *testing.T) {
	for _, v := range []string{"/v2", "/v3"} {
		t.Run(v, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer test-only" {
					t.Error("unexpected request")
				}
				switch r.URL.RequestURI() {
				case v + "/projects":
					w.Write([]byte(`[{"project_id":"` + id + `","name":"Lab","path":"private"}]`))
				case v + "/projects/" + id + "/nodes":
					w.Write([]byte(`[{"node_id":"n","name":"a","node_type":"qemu","properties":{"image":"private"},"status":"started","x":-1}]`))
				case v + "/projects/" + id + "/links":
					w.Write([]byte(`[{"link_id":"wire","capture_file_name":"private","nodes":[{"node_id":"n","adapter_number":0,"port_number":1,"label":{"text":"Gi1"}}]}]`))
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer srv.Close()
			c, e := New(srv.URL+v+"/", "Bearer test-only")
			if e != nil {
				t.Fatal(e)
			}
			p, e := c.Projects(t.Context())
			if e != nil || len(p) != 1 || p[0].Name != "Lab" {
				t.Fatal(p, e)
			}
			top, e := c.Topology(t.Context(), id)
			if e != nil || len(top.Nodes) != 1 || len(top.Links) != 1 || top.Links[0].Nodes[0].Label.Text != "Gi1" {
				t.Fatal(top, e)
			}
			b, _ := json.Marshal([]any{p, top})
			if strings.Contains(string(b), "private") {
				t.Fatal("unexpected private field")
			}
			if _, e = c.Topology(t.Context(), "../other"); e != ErrRead {
				t.Fatal(e)
			}
		})
	}
}
func TestBoundaries(t *testing.T) {
	for _, base := range []string{"http://example.org/v2", "https://user@example.org/v2", "https://example.org/v3?x", "https://example.org/v1", "http://127.0.0.1/v2/projects"} {
		if _, e := New(base, ""); e == nil {
			t.Error(base)
		}
	}
	if _, e := New("https://example.org/v3", "Basic x\r\n"); e == nil {
		t.Error("header injection")
	}
	for _, code := range []int{302, 401, 403, 500, 200} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v2/projects" {
				t.Error("redirect followed")
			}
			w.Header().Set("Location", "/other")
			w.WriteHeader(code)
			w.Write([]byte("private"))
		}))
		c, _ := New(srv.URL+"/v2", "")
		_, e := c.Projects(t.Context())
		srv.Close()
		want := ErrRead
		if code == 401 || code == 403 {
			want = ErrAccess
		}
		if e != want {
			t.Error(code, e)
		}
	}
}
