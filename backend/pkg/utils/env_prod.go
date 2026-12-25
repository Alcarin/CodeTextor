//go:build !dev

package utils

// isDevMode returns false for production builds (where 'dev' tag is absent).
func isDevMode() bool {
	return false
}

// IsDevMode reports whether the binary was compiled in development mode (e.g. wails dev).
func IsDevMode() bool {
	return false
}
