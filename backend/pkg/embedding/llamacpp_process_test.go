package embedding

import (
	"bytes"
	"io"
	"testing"
)

func TestBoundedBufferLargeWriteNoShortWrite(t *testing.T) {
	b := newBoundedBuffer(16 * 1024)
	payload := bytes.Repeat([]byte("x"), 32*1024)

	n, err := io.Copy(b, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("io.Copy failed (likely io.ErrShortWrite): %v", err)
	}
	if n != int64(len(payload)) {
		t.Fatalf("copied %d bytes, want %d", n, len(payload))
	}
	if got := len(b.String()); got != 16*1024 {
		t.Fatalf("buffered len = %d, want %d", got, 16*1024)
	}
}

func TestRoundUpBatchBucketNeverShrinksBelowActualCount(t *testing.T) {
	if got := roundUpBatchBucket(16, 8); got < 16 {
		t.Fatalf("roundUpBatchBucket(16, 8) = %d, must be >= 16", got)
	}
	if got := roundUpBatchBucket(10, 8); got < 10 {
		t.Fatalf("roundUpBatchBucket(10, 8) = %d, must be >= 10", got)
	}
	if got := roundUpBatchBucket(5, 8); got != 8 {
		t.Fatalf("roundUpBatchBucket(5, 8) = %d, want 8", got)
	}
}
