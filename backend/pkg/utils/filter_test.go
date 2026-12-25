package utils

import (
	"path/filepath"
	"testing"
)

func TestShouldSkipPath_LockfilesAcrossSupportedLanguages(t *testing.T) {
	root := filepath.FromSlash("/repo")
	patterns := []string{
		"node_modules", ".git", ".cache", "dist", "build",
		"*.lock",
		"package-lock.json",
		"npm-shrinkwrap.json",
		"pnpm-lock.yaml",
		"bun.lockb",
		"go.sum",
		"packages.lock.json",
		"Package.resolved",
		"gradle.lockfile",
		"vcpkg-lock.json",
	}

	shouldSkip := []string{
		"frontend/package-lock.json",
		"npm-shrinkwrap.json",
		"web/pnpm-lock.yaml",
		"frontend/yarn.lock",
		"app/bun.lock",
		"app/bun.lockb",
		"go.sum",
		"submod/go.sum",
		"Cargo.lock",
		"python/poetry.lock",
		"python/Pipfile.lock",
		"python/uv.lock",
		"php/composer.lock",
		"dotnet/packages.lock.json",
		"ios/Package.resolved",
		"android/gradle.lockfile",
		"mobile/pubspec.lock",
		"cpp/conan.lock",
		"cpp/vcpkg-lock.json",
	}
	for _, rel := range shouldSkip {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if !ShouldSkipPath(root, abs, patterns, true) {
			t.Errorf("expected lockfile %q to be skipped", rel)
		}
	}

	shouldKeep := []string{
		"frontend/package.json",
		"go.mod",
		"Cargo.toml",
		"pyproject.toml",
		"composer.json",
		"Package.swift",
		"build.gradle.kts",
		"pubspec.yaml",
		"src/lock.go",
		"src/mutex_lock.ts",
		"src/lockfile_parser.py",
	}
	for _, rel := range shouldKeep {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if ShouldSkipPath(root, abs, patterns, true) {
			t.Errorf("expected manifest/source file %q NOT to be skipped", rel)
		}
	}
}
