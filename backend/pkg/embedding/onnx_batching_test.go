package embedding

import "testing"

func TestPlanTokenBudgetBatches(t *testing.T) {
	// 16 short chunks (20 tok -> bucket 32) + 8 long chunks (400 tok -> bucket 512)
	// With budget 2048 & maxBatch 32:
	// - All 16 short chunks fit in 1 batch: 16 * 32 = 512 <= 2048
	// - The 8 long chunks split into 2 batches of 4: 4 * 512 = 2048 <= 2048
	lengths := make([]int, 0, 24)
	for i := 0; i < 8; i++ {
		lengths = append(lengths, 20, 400, 25)
	}

	batches := planTokenBudgetBatches(lengths, 2048, 32, 512)
	if len(batches) != 3 {
		t.Fatalf("expected 3 batches (16 short + 4 long + 4 long), got %d: %v", len(batches), batches)
	}
	if len(batches[0]) != 16 {
		t.Fatalf("expected first batch to pack all 16 short chunks, got %d", len(batches[0]))
	}
	if len(batches[1]) != 4 || len(batches[2]) != 4 {
		t.Fatalf("expected long 512-bucket chunks to be capped at 4 per batch, got %d and %d", len(batches[1]), len(batches[2]))
	}
}

func TestRoundUpSeqBucketLongContextModels(t *testing.T) {
	cases := []struct {
		seqLen    int
		maxSeqLen int
		want      int
	}{
		{20, 512, 32},
		{256, 512, 256},
		{257, 512, 512},
		{110, 128, 128},
		{200, 256, 256},
		{520, 8192, 1024},
		{1500, 8192, 2048},
		{2500, 4096, 4096},
		{9000, 8192, 8192},
	}
	for _, tc := range cases {
		if got := roundUpSeqBucket(tc.seqLen, tc.maxSeqLen); got != tc.want {
			t.Errorf("roundUpSeqBucket(%d, %d) = %d, want %d", tc.seqLen, tc.maxSeqLen, got, tc.want)
		}
	}
}
