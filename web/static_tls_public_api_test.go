package web_test

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/registry"
	"github.com/micro-community/micro/v3/web"
)

func webServiceAddress(t *testing.T, reg registry.Registry, name string) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		svcs, err := reg.GetService(name)
		if err == nil && len(svcs) > 0 && len(svcs[0].Nodes) > 0 {
			return svcs[0].Nodes[0].Address
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("web service %q not registered", name)
	return ""
}

func TestPublicWebStaticDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("static home"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "asset.txt"), []byte("static asset"), 0o600); err != nil {
		t.Fatal(err)
	}

	reg := registry.NewMemoryRegistry()
	svc := web.NewService(
		web.Name("public-web-static"),
		web.Address("127.0.0.1:0"),
		web.Registry(reg),
		web.StaticDir(dir),
		web.HandleSignal(false),
		web.Context(context.Background()),
	)
	if err := svc.Start(); err != nil {
		t.Fatal(err)
	}
	defer svc.Stop()
	addr := webServiceAddress(t, reg, "public-web-static")

	for path, want := range map[string]string{"/": "static home", "/asset.txt": "static asset"} {
		resp, err := http.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || string(body) != want {
			t.Fatalf("GET %s: status=%d body=%q", path, resp.StatusCode, body)
		}
	}
}

func TestPublicWebSelfSignedTLS(t *testing.T) {
	reg := registry.NewMemoryRegistry()
	svc := web.NewService(
		web.Name("public-web-tls"),
		web.Address("127.0.0.1:0"),
		web.Registry(reg),
		web.Secure(true),
		web.HandleSignal(false),
		web.Context(context.Background()),
	)
	svc.HandleFunc("/hello", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "hello tls")
	})
	if err := svc.Start(); err != nil {
		t.Fatal(err)
	}
	defer svc.Stop()
	addr := webServiceAddress(t, reg, "public-web-tls")

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, err := client.Get("https://" + addr + "/hello")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "hello tls" {
		t.Fatalf("https response: status=%d body=%q", resp.StatusCode, body)
	}
	plainResp, err := http.Get("http://" + addr + "/hello")
	if err != nil {
		t.Fatal(err)
	}
	plainResp.Body.Close()
	if plainResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("plain HTTP status = %d, want 400", plainResp.StatusCode)
	}
}
