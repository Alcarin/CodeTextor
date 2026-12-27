package store

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"sync"
)

type scoredChunkID struct {
	id    string
	score float64
}

// vectorCache holds a compact, L2-normalized flat float32 matrix of all chunk
// embeddings for a single embedding model in RAM. Because every stored vector
// and the query vector are unit-normalized, cosine similarity reduces to a
// pure contiguous dot-product with zero SQLite I/O and zero per-row allocations.
type vectorCache struct {
	loadMu     sync.Mutex // Serializes SQLite reloads to prevent thundering herd
	mu         sync.RWMutex
	generation uint64
	valid      bool
	modelID    string
	dim        int
	ids        []string
	vectors    []float32 // len == len(ids) * dim, L2-normalized
}

func (c *vectorCache) invalidate() {
	c.mu.Lock()
	c.generation++
	c.valid = false
	c.ids = nil
	c.vectors = nil
	c.modelID = ""
	c.dim = 0
	c.mu.Unlock()
}

// ensureLoaded populates the cache from SQLite if it is invalidated or holds a
// different model/dimension.
func (c *vectorCache) ensureLoaded(db *sql.DB, modelID string, dim int) error {
	c.mu.RLock()
	if c.valid && c.modelID == modelID && c.dim == dim {
		c.mu.RUnlock()
		return nil
	}
	c.mu.RUnlock()

	c.loadMu.Lock()
	defer c.loadMu.Unlock()

	for {
		c.mu.RLock()
		if c.valid && c.modelID == modelID && c.dim == dim {
			c.mu.RUnlock()
			return nil
		}
		capturedGen := c.generation
		c.mu.RUnlock()

		rows, err := db.Query(`
			SELECT c.id, c.embedding
			FROM chunks c
			WHERE c.embedding_model_id = ?
		`, modelID)
		if err != nil {
			return fmt.Errorf("failed to load chunk embeddings into cache: %w", err)
		}

		expectedBytes := dim * 4
		ids := make([]string, 0, 256)
		vectors := make([]float32, 0, 256*dim)
		tmp := make([]float32, dim)

		var id string
		var embBytes []byte
		var scanErr error
		for rows.Next() {
			if err := rows.Scan(&id, &embBytes); err != nil {
				scanErr = fmt.Errorf("failed to scan chunk embedding for cache: %w", err)
				break
			}
			if len(embBytes) != expectedBytes {
				continue
			}
			var normSq float64
			for i := 0; i < dim; i++ {
				off := i * 4
				v := math.Float32frombits(binary.LittleEndian.Uint32(embBytes[off : off+4]))
				tmp[i] = v
				normSq += float64(v) * float64(v)
			}
			if normSq == 0 {
				continue
			}
			invNorm := float32(1.0 / math.Sqrt(normSq))
			for i := 0; i < dim; i++ {
				tmp[i] *= invNorm
			}
			ids = append(ids, id)
			vectors = append(vectors, tmp...)
		}
		rowsErr := rows.Err()
		_ = rows.Close()
		if scanErr != nil {
			return scanErr
		}
		if rowsErr != nil {
			return fmt.Errorf("error iterating chunk embeddings for cache: %w", rowsErr)
		}

		c.mu.Lock()
		if c.generation != capturedGen {
			// A concurrent write invalidated the cache while we were scanning SQLite; retry.
			c.mu.Unlock()
			continue
		}
		c.ids = ids
		c.vectors = vectors
		c.modelID = modelID
		c.dim = dim
		c.valid = true
		c.mu.Unlock()
		return nil
	}
}

// topK scans the contiguous L2-normalized vectors in RAM and returns up to k
// highest-scoring chunk IDs.
func (c *vectorCache) topK(queryNormalized []float32, k int) []scoredChunkID {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if k <= 0 || !c.valid || len(c.ids) == 0 || c.dim != len(queryNormalized) {
		return nil
	}

	dim := c.dim
	n := len(c.ids)
	vecs := c.vectors

	top := make([]scoredChunkID, 0, k)
	minIdx := 0

	for i := 0; i < n; i++ {
		row := vecs[i*dim : (i+1)*dim]
		var dot float32
		for j := 0; j < dim; j++ {
			dot += queryNormalized[j] * row[j]
		}
		score := float64(dot)

		if len(top) < k {
			top = append(top, scoredChunkID{id: c.ids[i], score: score})
			if len(top) == k {
				minIdx = 0
				for m := 1; m < len(top); m++ {
					if top[m].score < top[minIdx].score {
						minIdx = m
					}
				}
			}
		} else if score > top[minIdx].score {
			top[minIdx] = scoredChunkID{id: c.ids[i], score: score}
			minIdx = 0
			for m := 1; m < len(top); m++ {
				if top[m].score < top[minIdx].score {
					minIdx = m
				}
			}
		}
	}

	return top
}
