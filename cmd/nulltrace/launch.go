package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"nulltrace/internal/api"
)

// Pass only a private file path to the OS. The redirect fragment never goes
// into the HTTP request, and the page clears it before redeeming the code.
func launchPage(host, code string) (string, error) {
	dir, err := os.MkdirTemp("", "nulltrace-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "dashboard.html")
	html := fmt.Sprintf(`<!doctype html><meta charset="utf-8"><meta name="referrer" content="no-referrer"><title>Opening NULLTRACE</title><script>location.replace("http://%s/launch#%s")</script>`, host, code)
	if err = os.WriteFile(path, []byte(html), 0600); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

func openDashboard(ctx context.Context, host string, s *api.Server, stderr io.Writer) {
	path, err := launchPage(host, s.LaunchCode())
	if err != nil {
		fmt.Fprintln(stderr, "Could not create private dashboard launch file.")
		return
	}
	defer os.RemoveAll(filepath.Dir(path))
	ctx, cancel := context.WithTimeout(ctx, api.LaunchLifetime)
	defer cancel()
	cmd := browserCommand(path)
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(stderr, "Open this private file within one minute:", path)
	} else {
		go func() {
			if cmd.Wait() != nil && ctx.Err() == nil {
				fmt.Fprintln(stderr, "Browser launch failed. Open the temporary file before it expires:", path)
			}
		}()
	}
	<-ctx.Done()
}

func browserCommand(path string) *exec.Cmd {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		key = strings.ToUpper(key)
		if !strings.HasPrefix(key, "NULLTRACE_") && !strings.HasPrefix(key, "NETDOCTOR_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	return cmd
}
