package services

import (
	"CodeTextor/backend/pkg/embedding"
	"CodeTextor/backend/pkg/models"
	"fmt"
	"log"
	"os"
	stdruntime "runtime"
	"strings"
)

const llamaCppRuntimePathKey = "llamacpp_runtime_path"

// GetLlamaCppRuntimeSettings returns the persisted llama-server binary path and live availability.
func (s *ProjectService) GetLlamaCppRuntimeSettings() (*models.LlamaCppRuntimeSettings, error) {
	return s.buildLlamaCppRuntimeSettings(), nil
}

// UpdateLlamaCppRuntimeSettings saves a custom llama-server binary path and applies it immediately.
func (s *ProjectService) UpdateLlamaCppRuntimeSettings(path string) (*models.LlamaCppRuntimeSettings, error) {
	sanitized := strings.TrimSpace(path)
	if sanitized == "" {
		if err := s.configStore.DeleteValue(llamaCppRuntimePathKey); err != nil {
			return nil, fmt.Errorf("failed to clear llama.cpp runtime path: %w", err)
		}
	} else {
		if err := s.configStore.SetValue(llamaCppRuntimePathKey, sanitized); err != nil {
			return nil, fmt.Errorf("failed to save llama.cpp runtime path: %w", err)
		}
	}
	s.llamaCppRuntimePath = sanitized
	embedding.ConfigureLlamaServerPath(sanitized)
	return s.buildLlamaCppRuntimeSettings(), nil
}

// TestLlamaCppRuntimePath validates a user-provided llama-server executable path.
func (s *ProjectService) TestLlamaCppRuntimePath(path string) (*models.LlamaCppRuntimeTestResult, error) {
	sanitized := strings.TrimSpace(path)
	if sanitized == "" {
		resolved, err := embedding.ResolveLlamaServerPath()
		if err != nil {
			return &models.LlamaCppRuntimeTestResult{
				Success: false,
				Message: "No custom path set and managed llama-server runtime is not installed yet.",
				Error:   err.Error(),
			}, nil
		}
		return &models.LlamaCppRuntimeTestResult{
			Success: true,
			Message: fmt.Sprintf("Using managed llama-server binary at %s.", resolved),
		}, nil
	}

	info, err := os.Stat(sanitized)
	if err != nil {
		return &models.LlamaCppRuntimeTestResult{
			Success: false,
			Message: "Unable to access the specified llama-server binary.",
			Error:   err.Error(),
		}, nil
	}
	if info.IsDir() {
		return &models.LlamaCppRuntimeTestResult{
			Success: false,
			Message: fmt.Sprintf("The provided path points to a directory. Select the %s executable.", embedding.LlamaServerBinaryName()),
		}, nil
	}
	return &models.LlamaCppRuntimeTestResult{
		Success: true,
		Message: "llama-server executable found and ready to use (no restart required).",
	}, nil
}

// DownloadLlamaCppRuntime downloads and extracts the managed llama-server runtime for this OS/arch.
func (s *ProjectService) DownloadLlamaCppRuntime() error {
	log.Printf("[ProjectService] Starting llama.cpp runtime download...")
	// Stop any running llama-server sidecars first so Windows releases file locks on .exe/.dll files.
	if s.coordinator != nil {
		s.coordinator.UnloadLlamaCppClients()
	}
	progressCb := func(p embedding.DownloadProgress) {
		if s.eventEmitter != nil {
			s.eventEmitter("llamacpp_runtime_download_progress", p)
		}
	}

	if err := s.modelDownloader.DownloadLlamaCppRuntime(progressCb); err != nil {
		log.Printf("[ProjectService] Error downloading llama.cpp runtime: %v", err)
		return err
	}

	// Clear any stale custom override so ResolveLlamaServerPath picks the freshly downloaded managed binary.
	_, err := s.UpdateLlamaCppRuntimeSettings("")
	return err
}

func (s *ProjectService) buildLlamaCppRuntimeSettings() *models.LlamaCppRuntimeSettings {
	activePath, err := embedding.ResolveLlamaServerPath()
	available := err == nil

	hint := "Vulkan GPU (automatic CPU fallback)"
	if stdruntime.GOOS == "darwin" {
		hint = "Apple Metal GPU (automatic CPU fallback)"
	}

	return &models.LlamaCppRuntimeSettings{
		BinaryPath:       strings.TrimSpace(s.llamaCppRuntimePath),
		ActivePath:       activePath,
		RuntimeAvailable: available,
		BackendHint:      hint,
	}
}
