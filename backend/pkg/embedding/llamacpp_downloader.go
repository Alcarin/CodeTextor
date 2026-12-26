package embedding

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"CodeTextor/backend/pkg/utils"

	_ "embed"
)

//go:embed llamacpp_manifest.json
var llamaCppManifestData []byte

var (
	llamaServerPathMu sync.RWMutex
	llamaServerPath   string
)

// ConfigureLlamaServerPath overrides the auto-detected llama-server binary path.
func ConfigureLlamaServerPath(path string) {
	llamaServerPathMu.Lock()
	llamaServerPath = strings.TrimSpace(path)
	llamaServerPathMu.Unlock()
}

// LlamaServerBinaryName returns the platform-specific executable name.
func LlamaServerBinaryName() string {
	if runtime.GOOS == "windows" {
		return "llama-server.exe"
	}
	return "llama-server"
}

// GetLlamaCppRuntimeDir returns <configDir>/bin/llamacpp.
func GetLlamaCppRuntimeDir() (string, error) {
	configDir, err := utils.GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "bin", "llamacpp"), nil
}

// ResolveLlamaServerPath locates the llama-server executable, checking any configured
// override first and then the managed CodeTextor runtime directory.
func ResolveLlamaServerPath() (string, error) {
	llamaServerPathMu.RLock()
	override := llamaServerPath
	llamaServerPathMu.RUnlock()

	if override != "" {
		if fileExists(override) {
			return override, nil
		}
		return "", fmt.Errorf("configured llama-server binary not found at %s", override)
	}

	dir, err := GetLlamaCppRuntimeDir()
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(dir, LlamaServerBinaryName())
	if fileExists(candidate) {
		return candidate, nil
	}
	return "", fmt.Errorf("llama-server binary not found in %s", dir)
}

// IsLlamaServerAvailable reports whether a runnable llama-server binary is present locally.
func IsLlamaServerAvailable() bool {
	_, err := ResolveLlamaServerPath()
	return err == nil
}

// DownloadLlamaCppRuntime downloads, verifies (SHA256), and extracts the llama.cpp runtime
// (llama-server + GPU/CPU shared libraries) for the current OS/architecture.
func (d *Downloader) DownloadLlamaCppRuntime(progress DownloadProgressCallback) error {
	var manifest RuntimeManifest
	if err := json.Unmarshal(llamaCppManifestData, &manifest); err != nil {
		return fmt.Errorf("failed to parse embedded llamacpp manifest: %w", err)
	}

	platform := fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH)
	assets, ok := manifest.Assets[platform]
	if !ok {
		return fmt.Errorf("unsupported platform for llama.cpp runtime: %s", platform)
	}

	targetDir, err := GetLlamaCppRuntimeDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create llamacpp runtime dir: %w", err)
	}

	for _, asset := range assets {
		tempPath := filepath.Join(os.TempDir(), asset.Name+".download")
		log.Printf("[Downloader] Downloading llama.cpp runtime %s (%s)...", asset.Name, manifest.Version)
		if err := downloadFileWithProgress(asset.Name, asset.URL, tempPath, "runtime:download", progress); err != nil {
			return err
		}
		defer os.Remove(tempPath)

		if err := verifyHash(tempPath, asset.Hash, asset.HashType); err != nil {
			return fmt.Errorf("hash verification failed for %s: %w", asset.Name, err)
		}

		log.Printf("[Downloader] Extracting llama.cpp runtime to %s...", targetDir)
		switch {
		case strings.HasSuffix(asset.URL, ".zip"):
			if err := extractLlamaZip(tempPath, targetDir); err != nil {
				return err
			}
		case strings.HasSuffix(asset.URL, ".tar.gz"), strings.HasSuffix(asset.URL, ".tgz"):
			if err := extractLlamaTarGz(tempPath, targetDir); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported archive format for %s", asset.URL)
		}
	}

	if !IsLlamaServerAvailable() {
		return fmt.Errorf("llama-server executable missing after extraction in %s", targetDir)
	}
	return nil
}

// isLlamaRuntimeFile keeps llama-server and companion shared libraries while skipping
// unrelated CLI tools (llama-bench, llama-quantize, etc.) to save disk space.
func isLlamaRuntimeFile(baseName string) bool {
	lower := strings.ToLower(baseName)
	if lower == "llama-server" || lower == "llama-server.exe" {
		return true
	}
	if strings.HasSuffix(lower, ".dll") || strings.HasSuffix(lower, ".dylib") || strings.HasSuffix(lower, ".metallib") {
		return true
	}
	if strings.Contains(lower, ".so") {
		return true
	}
	return false
}

func extractLlamaZip(src, destDir string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(f.Name)
		if !isLlamaRuntimeFile(base) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeExtractedRuntimeFile(filepath.Join(destDir, base), rc, f.Mode())
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractLlamaTarGz(src, destDir string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		base := filepath.Base(hdr.Name)
		if !isLlamaRuntimeFile(base) {
			continue
		}
		outPath := filepath.Join(destDir, base)
		switch hdr.Typeflag {
		case tar.TypeReg:
			if err := writeExtractedRuntimeFile(outPath, tr, os.FileMode(hdr.Mode)); err != nil {
				return err
			}
		case tar.TypeSymlink:
			_ = os.Remove(outPath)
			target := filepath.Base(hdr.Linkname)
			if err := os.Symlink(target, outPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeExtractedRuntimeFile(outPath string, r io.Reader, mode os.FileMode) error {
	if mode == 0 {
		mode = 0755
	} else {
		mode |= 0111
	}
	out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, r)
	return err
}
