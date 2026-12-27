package embedding

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestUntarArchiveExtractsValidFilesAndBlocksTraversal(t *testing.T) {
	// 1. Happy path: valid nested directory and file
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	payload := []byte("hello runtime")
	if err := tw.WriteHeader(&tar.Header{Name: "sub/", Typeflag: tar.TypeDir, Mode: 0755}); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Name: "sub/model.bin", Typeflag: tar.TypeReg, Mode: 0644, Size: int64(len(payload))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gz.Close()

	dest := t.TempDir()
	if err := untarArchive(bytes.NewReader(buf.Bytes()), dest); err != nil {
		t.Fatalf("untarArchive valid archive failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "sub", "model.bin"))
	if err != nil {
		t.Fatalf("expected extracted file: %v", err)
	}
	if string(got) != "hello runtime" {
		t.Fatalf("content = %q, want %q", string(got), "hello runtime")
	}

	// 2. Traversal path must be rejected
	var bad bytes.Buffer
	gzBad := gzip.NewWriter(&bad)
	twBad := tar.NewWriter(gzBad)
	_ = twBad.WriteHeader(&tar.Header{Name: "../escape.txt", Typeflag: tar.TypeReg, Mode: 0644, Size: 4})
	_, _ = twBad.Write([]byte("evil"))
	_ = twBad.Close()
	_ = gzBad.Close()

	if err := untarArchive(bytes.NewReader(bad.Bytes()), dest); err == nil {
		t.Fatal("expected untarArchive to reject ../escape.txt")
	}
}

func TestUnzipArchiveExtractsFilteredFiles(t *testing.T) {
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w1, _ := zw.Create("lib/onnxruntime.dll")
	_, _ = w1.Write([]byte("dll-bytes"))
	w2, _ := zw.Create("README.txt")
	_, _ = w2.Write([]byte("ignored"))
	_ = zw.Close()
	_ = f.Close()

	dest := t.TempDir()
	if err := unzipArchive(zipPath, dest, []string{"onnxruntime.dll"}); err != nil {
		t.Fatalf("unzipArchive failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "onnxruntime.dll"))
	if err != nil {
		t.Fatalf("expected onnxruntime.dll to be extracted: %v", err)
	}
	if string(got) != "dll-bytes" {
		t.Fatalf("content = %q, want dll-bytes", string(got))
	}
	if _, err := os.Stat(filepath.Join(dest, "README.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected README.txt to be filtered out")
	}
}
