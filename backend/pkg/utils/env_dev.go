//go:build dev

package utils

// isDevMode returns true if the application was built with the 'dev' tag.
func isDevMode() bool {
	return true
}

// IsDevMode reports whether the binary was compiled in development mode (e.g. wails dev).
func IsDevMode() bool {
	return true
}
