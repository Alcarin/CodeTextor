//go:build !windows

package embedding

// DetectBestDirectMLDeviceID returns 0 on non-Windows platforms.
func DetectBestDirectMLDeviceID() int {
	return 0
}
