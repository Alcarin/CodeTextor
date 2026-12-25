/*
  File: token_estimator.go
  Purpose: Fast, zero-allocation, code-aware token estimator for semantic chunking.
  Author: CodeTextor project
  Notes: Approximates subword token counts across WordPiece (BGE/MiniLM),
         SentencePiece/Unigram (XLM-R/E5), and BPE (Nomic/Jina/CodeBERT) tokenizers
         without loading a model-specific tokenizer during AST chunking.
*/

package chunker

import "unicode/utf8"

// EstimateTokenCount estimates the number of subword tokens a text (code or prose)
// will expand into under modern Transformer tokenizers (BPE / SentencePiece / WordPiece).
//
// Unlike naive `len(text)/4` English-prose heuristics (which under-count source code
// by ~1.6x-1.8x and cause silent 512-token truncation), this single-pass O(N) estimator:
//   - Splits camelCase and PascalCase identifiers into subwords
//   - Splits long words/identifiers (>6 runes) into ~3-char subword chunks
//   - Groups digit runs into ~3-digit chunks
//   - Counts code punctuation/operators individually (matching SentencePiece/WordPiece
//     and preventing bucket-spill on dense code lines)
//   - Accounts for standalone whitespace-before-punctuation splits and CJK/non-ASCII scripts
func EstimateTokenCount(text string) int {
	n := len(text)
	if n == 0 {
		return 0
	}

	tokens := 0
	spacePunctHits := 0
	prevWasSpace := false
	i := 0
	for i < n {
		b := text[i]

		// Fast path: ASCII whitespace
		if b == ' ' || b == '\t' || b == '\r' || b == '\n' {
			prevWasSpace = true
			i++
			continue
		}

		// Fast path: ASCII identifier/word run with camelCase awareness
		if isASCIILetter(b) {
			prevWasSpace = false
			subLen := 0
			for i < n && isASCIILetter(text[i]) {
				cur := text[i]
				if subLen > 0 && isASCIIUpper(cur) {
					prev := text[i-1]
					// Split on lower->Upper (camelCase) or ACRONYM->Word (HTTPServer)
					if isASCIILower(prev) || (isASCIIUpper(prev) && i+1 < n && isASCIILower(text[i+1])) {
						tokens += subwordTokens(subLen)
						subLen = 0
					}
				}
				subLen++
				i++
			}
			if subLen > 0 {
				tokens += subwordTokens(subLen)
			}
			continue
		}

		// Fast path: ASCII digit run (~3 digits per subword token)
		if b >= '0' && b <= '9' {
			prevWasSpace = false
			start := i
			for i < n && text[i] >= '0' && text[i] <= '9' {
				i++
			}
			tokens += (i - start + 2) / 3
			continue
		}

		// Fast path: ASCII punctuation / operators
		if b < utf8.RuneSelf {
			if prevWasSpace {
				// SentencePiece emits a standalone leading-space token before punctuation
				// (" {", " +", " :="); counting half balances SentencePiece vs WordPiece/BPE.
				spacePunctHits++
				if spacePunctHits%2 == 1 {
					tokens++
				}
			}
			prevWasSpace = false

			// Repeated identical punctuation (e.g., "---", "===", "///", "\"\"\"")
			if i+2 < n && text[i+1] == b && text[i+2] == b {
				start := i
				for i < n && text[i] == b {
					i++
				}
				tokens += (i - start + 1) / 2
				continue
			}

			tokens++
			i++
			continue
		}

		// Non-ASCII UTF-8 rune handling (accented scripts, Cyrillic, CJK, emoji)
		prevWasSpace = false
		r, size := utf8.DecodeRuneInString(text[i:])
		if isCJKOrSymbolRune(r) {
			tokens++
			i += size
			continue
		}

		// Contiguous non-ASCII alphabetic/word run (~4 runes per token)
		runeCount := 0
		for i < n && text[i] >= utf8.RuneSelf {
			r2, sz := utf8.DecodeRuneInString(text[i:])
			if isCJKOrSymbolRune(r2) {
				break
			}
			runeCount++
			i += sz
		}
		if runeCount > 0 {
			tokens += (runeCount + 3) / 4
		}
	}

	return tokens
}

func subwordTokens(length int) int {
	if length <= 0 {
		return 0
	}
	if length <= 6 {
		return 1
	}
	return 1 + (length-6+2)/3
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIUpper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func isASCIILower(b byte) bool {
	return b >= 'a' && b <= 'z'
}

func isCJKOrSymbolRune(r rune) bool {
	return r >= 0x2E80
}
