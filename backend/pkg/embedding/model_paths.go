package embedding

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"CodeTextor/backend/pkg/models"
	"CodeTextor/backend/pkg/utils"
)

// SanitizeModelID converts a model ID into a filesystem-safe directory name.
func SanitizeModelID(id string) string {
	clean := strings.TrimSpace(id)
	clean = strings.ReplaceAll(clean, "..", "")
	clean = strings.ReplaceAll(clean, "/", "-")
	clean = strings.ReplaceAll(clean, "\\", "-")
	if clean == "" {
		return "model"
	}
	return clean
}

// DefaultModelFilename resolves the expected filename for an ONNX/GGUF model.
func DefaultModelFilename(meta *models.EmbeddingModelInfo) string {
	if meta == nil {
		return "model.onnx"
	}
	if meta.PreferredFilename != "" {
		return meta.PreferredFilename
	}
	if strings.EqualFold(meta.SourceType, "gguf") {
		return "model.gguf"
	}
	return "model.onnx"
}

// ResolveModelPath returns the expected path to the model file inside the models directory.
func ResolveModelPath(meta *models.EmbeddingModelInfo) (string, error) {
	if meta == nil || strings.TrimSpace(meta.ID) == "" {
		return "", fmt.Errorf("embedding model metadata missing id")
	}
	modelsDir, err := utils.GetModelsDir()
	if err != nil {
		return "", err
	}
	sanitized := SanitizeModelID(meta.ID)
	filename := DefaultModelFilename(meta)
	targetDir := filepath.Join(modelsDir, sanitized)
	return filepath.Join(targetDir, filename), nil
}

// fastEmbedCacheDir returns the cache path used by fastembed-go.
func fastEmbedCacheDir() (string, error) {
	modelsDir, err := utils.GetModelsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(modelsDir, "fastembed"), nil
}

// ResolveFastEmbedDir returns the expected directory containing the fastembed assets.
func ResolveFastEmbedDir(meta *models.EmbeddingModelInfo) (string, error) {
	if meta == nil {
		return "", fmt.Errorf("embedding model metadata missing")
	}
	modelID, err := mapFastEmbedModel(meta)
	if err != nil {
		return "", err
	}
	cacheDir, err := fastEmbedCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cacheDir, string(modelID)), nil
}

// isPathWithinDir checks whether target resolves inside baseDir (and is not baseDir itself).
func isPathWithinDir(baseDir, target string) bool {
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// RemoveLocalArtifacts deletes downloaded files for the given model inside the models directory.
// External custom paths outside the managed models directory are never deleted.
func RemoveLocalArtifacts(meta *models.EmbeddingModelInfo) error {
	if meta == nil || strings.TrimSpace(meta.ID) == "" {
		return fmt.Errorf("embedding model metadata missing id")
	}

	modelsDir, err := utils.GetModelsDir()
	if err != nil {
		return fmt.Errorf("failed to resolve models directory: %w", err)
	}

	if strings.EqualFold(meta.Backend, "fastembed") || strings.EqualFold(meta.SourceType, "fastembed") {
		dir, err := ResolveFastEmbedDir(meta)
		if err != nil {
			return err
		}
		if isPathWithinDir(modelsDir, dir) {
			if err := os.RemoveAll(dir); err != nil {
				return fmt.Errorf("failed to remove fastembed model directory: %w", err)
			}
		}
		return nil
	}

	sanitized := SanitizeModelID(meta.ID)
	modelDir := filepath.Join(modelsDir, sanitized)
	if isPathWithinDir(modelsDir, modelDir) {
		if err := os.RemoveAll(modelDir); err != nil {
			return fmt.Errorf("failed to remove model directory: %w", err)
		}
	}

	for _, p := range []string{meta.LocalPath, meta.TokenizerLocalPath} {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" || !isPathWithinDir(modelsDir, trimmed) {
			continue
		}
		if err := os.RemoveAll(trimmed); err != nil {
			return fmt.Errorf("failed to remove model artifact %s: %w", trimmed, err)
		}
	}

	return nil
}
