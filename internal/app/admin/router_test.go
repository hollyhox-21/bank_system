package admin

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRouterServesAdminIndex(t *testing.T) {
	links := Links{
		GrafanaURL:    "http://grafana.local/d/go",
		MailpitURL:    "http://mailpit.local",
		PrometheusURL: "http://prometheus.local",
		JaegerURL:     "http://jaeger.local",
	}
	server := httptest.NewServer(router(links, ":8080"))
	defer server.Close()

	resp, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatalf("get admin index: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	text := string(body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if !strings.Contains(text, `href="/docs"`) || !strings.Contains(text, `href="/pprof"`) {
		t.Fatalf("admin index does not contain docs and pprof links")
	}
	for _, link := range []string{links.GrafanaURL, links.MailpitURL, links.PrometheusURL, links.JaegerURL} {
		if !strings.Contains(text, link) {
			t.Fatalf("admin index does not contain link %s", link)
		}
	}
	if count := strings.Count(text, `target="_blank" rel="noopener noreferrer"`); count != 4 {
		t.Fatalf("expected 4 external links opening in new tab, got %d", count)
	}
}

func TestRouterServesPprofPage(t *testing.T) {
	server := httptest.NewServer(router(Links{}, ":8080"))
	defer server.Close()

	resp, err := http.Get(server.URL + "/pprof/")
	if err != nil {
		t.Fatalf("get pprof page: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	text := string(body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if !strings.Contains(text, `action="/pprof/profile"`) {
		t.Fatalf("pprof page does not contain cpu profile form")
	}
	for _, action := range []string{
		`action="/pprof/heap"`,
		`action="/pprof/goroutine"`,
		`action="/pprof/allocs"`,
		`action="/pprof/mutex"`,
		`action="/pprof/block"`,
		`action="/pprof/threadcreate"`,
	} {
		if !strings.Contains(text, action) {
			t.Fatalf("pprof page does not contain profile form %s", action)
		}
	}
}

func TestSwaggerHostUsesAPIAddr(t *testing.T) {
	cases := map[string]string{
		":9090":          "localhost:9090",
		"0.0.0.0:8080":   "localhost:8080",
		"127.0.0.1:8080": "127.0.0.1:8080",
	}
	for input, want := range cases {
		if got := swaggerHost(input); got != want {
			t.Fatalf("swaggerHost(%q): expected %q, got %q", input, want, got)
		}
	}
}
