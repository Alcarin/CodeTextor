package embedding

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// LlamaServerConfig configures a managed llama-server sidecar instance.
type LlamaServerConfig struct {
	BinaryPath     string
	ModelPath      string
	ContextSize    int
	BatchSize      int
	PoolingType    string
	GPULayers      int
	Threads        int
	StartupTimeout time.Duration
}

type boundedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
	max int
}

func newBoundedBuffer(maxBytes int) *boundedBuffer {
	return &boundedBuffer{max: maxBytes}
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	origLen := len(p)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.buf.Len()+len(p) > b.max {
		overflow := b.buf.Len() + len(p) - b.max
		if overflow >= b.buf.Len() {
			b.buf.Reset()
		} else {
			b.buf.Next(overflow)
		}
		if len(p) > b.max {
			p = p[len(p)-b.max:]
		}
	}
	if _, err := b.buf.Write(p); err != nil {
		return 0, err
	}
	return origLen, nil
}

func (b *boundedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(b.buf.String())
}

// llamaServerProcess manages the lifecycle of a single llama-server sidecar.
type llamaServerProcess struct {
	cmd        *exec.Cmd
	job        *processJob
	baseURL    string
	usedGPU    bool
	stderr     *boundedBuffer
	exitCh     chan error
	closed     atomic.Bool
	closeOnce  sync.Once
	httpClient *http.Client
}

func startLlamaServer(cfg LlamaServerConfig) (*llamaServerProcess, error) {
	if strings.TrimSpace(cfg.BinaryPath) == "" {
		return nil, fmt.Errorf("llama-server binary path is required")
	}
	if _, err := os.Stat(cfg.BinaryPath); err != nil {
		return nil, fmt.Errorf("llama-server binary not found at %s: %w", cfg.BinaryPath, err)
	}
	if strings.TrimSpace(cfg.ModelPath) == "" {
		return nil, fmt.Errorf("GGUF model path is required")
	}
	if _, err := os.Stat(cfg.ModelPath); err != nil {
		return nil, fmt.Errorf("GGUF model not found at %s: %w", cfg.ModelPath, err)
	}

	if cfg.ContextSize <= 0 {
		cfg.ContextSize = 2048
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = cfg.ContextSize
	}
	if cfg.BatchSize < cfg.ContextSize {
		cfg.BatchSize = cfg.ContextSize
	}
	if cfg.StartupTimeout <= 0 {
		cfg.StartupTimeout = 45 * time.Second
	}

	// Try GPU offload first when requested; automatically fall back to CPU (-ngl 0) if GPU init fails.
	if cfg.GPULayers != 0 {
		proc, err := launchLlamaServerOnce(cfg, cfg.GPULayers)
		if err == nil {
			return proc, nil
		}
		log.Printf("LlamaCpp: GPU startup failed (%v); retrying on CPU (-ngl 0)", err)
	}

	return launchLlamaServerOnce(cfg, 0)
}

func launchLlamaServerOnce(cfg LlamaServerConfig, gpuLayers int) (*llamaServerProcess, error) {
	port, err := findFreeLoopbackPort()
	if err != nil {
		return nil, fmt.Errorf("failed to allocate loopback port: %w", err)
	}

	args := buildLlamaServerArgs(cfg, port, gpuLayers)
	cmd := exec.Command(cfg.BinaryPath, args...)
	cmd.Dir = filepath.Dir(cfg.BinaryPath)
	configureSidecarCmd(cmd)

	stderr := newBoundedBuffer(16 * 1024)
	cmd.Stdout = io.Discard
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start llama-server: %w", err)
	}

	job, jobErr := attachToProcessJob(cmd)
	if jobErr != nil {
		log.Printf("LlamaCpp: warning: failed to attach OS job object: %v", jobErr)
	}

	proc := &llamaServerProcess{
		cmd:        cmd,
		job:        job,
		baseURL:    fmt.Sprintf("http://127.0.0.1:%d", port),
		usedGPU:    gpuLayers != 0,
		stderr:     stderr,
		exitCh:     make(chan error, 1),
		httpClient: &http.Client{Timeout: 2 * time.Second},
	}

	go func() {
		proc.exitCh <- cmd.Wait()
		close(proc.exitCh)
	}()

	if err := proc.waitUntilHealthy(cfg.StartupTimeout); err != nil {
		_ = proc.Close()
		diag := stderr.String()
		if diag != "" {
			return nil, fmt.Errorf("%w (stderr: %s)", err, tailString(diag, 600))
		}
		return nil, err
	}

	log.Printf("LlamaCpp: sidecar ready at %s (gpu=%v, ctx=%d, batch=%d, model=%s)",
		proc.baseURL, proc.usedGPU, cfg.ContextSize, cfg.BatchSize, filepath.Base(cfg.ModelPath))
	return proc, nil
}

func buildLlamaServerArgs(cfg LlamaServerConfig, port int, gpuLayers int) []string {
	args := []string{
		"--model", cfg.ModelPath,
		"--embeddings",
		"--host", "127.0.0.1",
		"--port", strconv.Itoa(port),
		"-c", strconv.Itoa(cfg.ContextSize),
		"-b", strconv.Itoa(cfg.BatchSize),
		"-ub", strconv.Itoa(cfg.BatchSize),
		"-ngl", strconv.Itoa(gpuLayers),
		"--no-webui",
	}
	if p := strings.TrimSpace(cfg.PoolingType); p != "" {
		args = append(args, "--pooling", p)
	} else {
		args = append(args, "--pooling", "mean")
	}
	if cfg.Threads > 0 {
		args = append(args, "-t", strconv.Itoa(cfg.Threads))
	}
	return args
}

func (p *llamaServerProcess) waitUntilHealthy(timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	healthURL := p.baseURL + "/health"
	for {
		select {
		case err := <-p.exitCh:
			if err == nil {
				return fmt.Errorf("llama-server exited unexpectedly before becoming healthy")
			}
			return fmt.Errorf("llama-server exited during startup: %w", err)
		case <-deadline.C:
			return fmt.Errorf("timed out after %s waiting for llama-server /health", timeout)
		case <-ticker.C:
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, healthURL, nil)
			resp, err := p.httpClient.Do(req)
			if err != nil {
				continue
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
	}
}

func (p *llamaServerProcess) BaseURL() string {
	return p.baseURL
}

func (p *llamaServerProcess) IsAlive() bool {
	if p.closed.Load() {
		return false
	}
	select {
	case <-p.exitCh:
		return false
	default:
		return true
	}
}

func (p *llamaServerProcess) Close() error {
	var closeErr error
	p.closeOnce.Do(func() {
		p.closed.Store(true)
		if p.cmd != nil && p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		if p.job != nil {
			if err := p.job.Close(); err != nil {
				closeErr = err
			}
		}
		if p.httpClient != nil {
			p.httpClient.CloseIdleConnections()
		}
		select {
		case <-p.exitCh:
		case <-time.After(3 * time.Second):
		}
	})
	return closeErr
}

func findFreeLoopbackPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("unexpected listener address type %T", ln.Addr())
	}
	return addr.Port, nil
}

func tailString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return "..." + s[len(s)-maxLen:]
}
