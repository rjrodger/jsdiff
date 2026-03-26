package jsdiff

import "unicode"

// SentenceDiffer diffs two strings sentence by sentence.
type SentenceDiffer struct {
	BaseDiffer
}

func isSentenceEndPunct(r rune) bool {
	return r == '.' || r == '!' || r == '?'
}

func (d *SentenceDiffer) Tokenize(value string, opts *DiffOptions) []string {
	runes := []rune(value)
	var result []string
	tokenStart := 0

	for i := 0; i < len(runes); i++ {
		if i == len(runes)-1 {
			result = append(result, string(runes[tokenStart:]))
			break
		}

		if isSentenceEndPunct(runes[i]) && i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
			// Push the sentence
			result = append(result, string(runes[tokenStart:i+1]))

			// Push the whitespace
			i++
			tokenStart = i
			for i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
				i++
			}
			result = append(result, string(runes[tokenStart:i+1]))

			tokenStart = i + 1
		}
	}

	return result
}

// DiffSentences diffs two blocks of text sentence by sentence.
func DiffSentences(oldStr, newStr string, opts *DiffOptions) []Change {
	return Diff(&SentenceDiffer{}, oldStr, newStr, opts)
}
