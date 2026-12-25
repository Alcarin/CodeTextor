package utils

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

// InitDevFileLogger tees Go's standard logger to <AppDataDir>/logs/dev-latest.log
// (i.e. .tmp/logs/dev-latest.log during `wails dev`) with microsecond timestamps.
// In production builds (without the `dev` build tag), it is a no-op.
func InitDevFileLogger() (string, func()) {
	if !IsDevMode() {
		return "", func() {}
	}

	appDir, err := GetAppDataDir()
	if err != nil {
		return "", func() {}
	}

	logsDir := filepath.Join(appDir, "logs")
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return "", func() {}
	}

	logPath := filepath.Join(logsDir, "dev-latest.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return "", func() {}
	}

	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	log.Printf("[DevLogger] Logging mirrored to %s", logPath)

	return logPath, func() {
		log.SetOutput(os.Stderr)
		_ = f.Close()
	}
}
