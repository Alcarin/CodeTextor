//go:build windows

package embedding

import "testing"

func TestEnumerateDXGIAdaptersSelectsDiscreteGPU(t *testing.T) {
	adapters, err := EnumerateDXGIAdapters()
	if err != nil {
		t.Fatalf("EnumerateDXGIAdapters failed: %v", err)
	}
	for _, a := range adapters {
		t.Logf("DXGI adapter #%d: %s | dedicated=%dMB shared=%dMB software=%v",
			a.Index, a.Name, a.DedicatedVRAMMB, a.SharedSystemMemMB, a.IsSoftware)
	}
	if len(adapters) == 0 {
		t.Skip("no DXGI adapters found")
	}

	best, ok := DetectBestDirectMLAdapter()
	if !ok {
		t.Fatal("expected DetectBestDirectMLAdapter to pick a hardware adapter")
	}
	if best.IsSoftware {
		t.Fatalf("expected hardware adapter, got software adapter %q", best.Name)
	}
	for _, a := range adapters {
		if !a.IsSoftware && a.DedicatedVRAMMB > best.DedicatedVRAMMB {
			t.Fatalf("expected highest VRAM adapter (%s: %dMB), picked %s (%dMB)",
				a.Name, a.DedicatedVRAMMB, best.Name, best.DedicatedVRAMMB)
		}
	}
}
