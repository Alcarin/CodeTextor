package mcp

import (
	"CodeTextor/backend/pkg/models"
	"CodeTextor/backend/pkg/services"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsLoopbackHost(t *testing.T) {
	allowed := []string{"localhost", "LOCALHOST", "sub.localhost", "127.0.0.1", "127.0.1.5", "::1", "[::1]"}
	for _, h := range allowed {
		if !isLoopbackHost(h) {
			t.Errorf("isLoopbackHost(%q) = false, want true", h)
		}
	}

	rejected := []string{"", "0.0.0.0", "::", "attacker.local", "myhost.local", "192.168.1.10", "example.com"}
	for _, h := range rejected {
		if isLoopbackHost(h) {
			t.Errorf("isLoopbackHost(%q) = true, want false", h)
		}
	}
}

func TestProtectLocalMCPHandler(t *testing.T) {
	mgr := &Manager{}
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	protected := mgr.protectLocalMCPHandler(okHandler, "127.0.0.1")

	tests := []struct {
		name       string
		host       string
		origin     string
		bodySize   int
		wantStatus int
	}{
		{name: "loopback no origin", host: "127.0.0.1:3030", wantStatus: http.StatusOK},
		{name: "localhost origin allowed", host: "localhost:3030", origin: "http://localhost:5173", wantStatus: http.StatusOK},
		{name: "evil origin blocked", host: "127.0.0.1:3030", origin: "https://evil.example", wantStatus: http.StatusForbidden},
		{name: "mDNS .local origin blocked", host: "127.0.0.1:3030", origin: "http://attacker.local", wantStatus: http.StatusForbidden},
		{name: "DNS rebinding host blocked", host: "rebind.attacker.com:3030", wantStatus: http.StatusForbidden},
		{name: "mDNS .local host blocked", host: "attacker.local:3030", wantStatus: http.StatusForbidden},
		{name: "oversized body rejected", host: "127.0.0.1:3030", bodySize: (2 << 20) + 128, wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReader(strings.Repeat("a", tc.bodySize))
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3030/mcp/demo", body)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			protected.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}

	// Non-loopback bind (e.g. 0.0.0.0 LAN exposure) allows same-host LAN origin
	// while still blocking third-party cross-origin requests.
	lanProtected := mgr.protectLocalMCPHandler(okHandler, "0.0.0.0")
	lanReq := httptest.NewRequest(http.MethodPost, "http://192.168.1.10:3030/mcp/demo", nil)
	lanReq.Host = "192.168.1.10:3030"
	lanReq.Header.Set("Origin", "http://192.168.1.10:3030")
	lanRec := httptest.NewRecorder()
	lanProtected.ServeHTTP(lanRec, lanReq)
	if lanRec.Code != http.StatusOK {
		t.Fatalf("same-host LAN origin status = %d, want %d", lanRec.Code, http.StatusOK)
	}

	evilLanReq := httptest.NewRequest(http.MethodPost, "http://192.168.1.10:3030/mcp/demo", nil)
	evilLanReq.Host = "192.168.1.10:3030"
	evilLanReq.Header.Set("Origin", "https://evil.example")
	evilLanRec := httptest.NewRecorder()
	lanProtected.ServeHTTP(evilLanRec, evilLanReq)
	if evilLanRec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin LAN status = %d, want %d", evilLanRec.Code, http.StatusForbidden)
	}
}

func TestIsPathWithinBase(t *testing.T) {
	base := t.TempDir()
	if !isPathWithinBase(base, base) {
		t.Fatal("expected base itself to be within base")
	}
	if !isPathWithinBase(base, base+"/sub/file.go") {
		t.Fatal("expected child path to be within base")
	}
	if isPathWithinBase(base, base+"/../outside.txt") {
		t.Fatal("expected parent traversal to be rejected")
	}
}

func TestExtractProjectIDFromPath(t *testing.T) {
	cases := map[string]string{
		"/":                  "",
		"/mcp":               "",
		"/mcp/":              "",
		"/mcp/my-proj":       "my-proj",
		"/MCP/my-proj/extra": "my-proj",
		"/direct-proj":       "direct-proj",
	}
	for path, want := range cases {
		if got := extractProjectIDFromPath(path); got != want {
			t.Errorf("extractProjectIDFromPath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestManagerLifecycleAndToggleToolFunctional(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", appData)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ps, err := services.NewProjectService(ctx)
	if err != nil {
		t.Fatalf("NewProjectService failed: %v", err)
	}
	defer ps.Close()

	proj, err := ps.CreateProject(services.CreateProjectRequest{
		Name:     "MCP Functional",
		RootPath: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	mgr, err := NewManager(ps, nil)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	defer mgr.Close()

	// Allocate a free ephemeral port so the test never collides with a running instance
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to reserve free port: %v", err)
	}
	freePort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	if _, err := mgr.UpdateConfig(models.MCPServerConfig{
		Host:           "127.0.0.1",
		Port:           freePort,
		Protocol:       models.MCPProtocolHTTP,
		MaxConnections: 8,
	}); err != nil {
		t.Fatalf("UpdateConfig failed: %v", err)
	}

	if err := mgr.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if !mgr.GetStatus().IsRunning {
		t.Fatal("expected MCP server to be running after Start")
	}

	// Verify existing project creates a bound server, while unknown project returns nil
	if srv := mgr.getServerForProject(proj.ID); srv == nil {
		t.Fatal("expected bound server for existing project")
	}
	if srv := mgr.getServerForProject("does-not-exist"); srv != nil {
		t.Fatal("expected nil server for non-existent project")
	}

	tools := mgr.GetTools()
	if len(tools) == 0 {
		t.Fatal("expected registered MCP tools")
	}
	targetTool := tools[0].Name
	if err := mgr.ToggleTool(targetTool); err != nil {
		t.Fatalf("ToggleTool(disable) failed: %v", err)
	}
	if err := mgr.ToggleTool(targetTool); err != nil {
		t.Fatalf("ToggleTool(enable) failed: %v", err)
	}

	if err := mgr.Stop(context.Background()); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if mgr.GetStatus().IsRunning {
		t.Fatal("expected MCP server to be stopped after Stop")
	}
}
