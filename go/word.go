package jsdiff

import (
	"regexp"
	"strings"
	"unicode"
)

// WordDiffer diffs two strings word by word.
// Whitespace is ignored when computing the diff but preserved in the output.
type WordDiffer struct {
	BaseDiffer
}

// wordTokenRegex matches: runs of word characters, runs of whitespace, or single punctuation chars.
var wordTokenRegex = regexp.MustCompile(`[\p{L}\p{N}_\x{AD}\x{C0}-\x{D6}\x{D8}-\x{F6}\x{F8}-\x{2C6}\x{2C8}-\x{2D7}\x{2DE}-\x{2FF}\x{1E00}-\x{1EFF}]+|\s+|[^\s\p{L}\p{N}_\x{AD}\x{C0}-\x{D6}\x{D8}-\x{F6}\x{F8}-\x{2C6}\x{2C8}-\x{2D7}\x{2DE}-\x{2FF}\x{1E00}-\x{1EFF}]`)

func (d *WordDiffer) Tokenize(value string, opts *DiffOptions) []string {
	parts := wordTokenRegex.FindAllString(value, -1)
	if parts == nil {
		return []string{}
	}

	// Stitch whitespace onto adjacent word/punctuation tokens
	tokens := make([]string, 0, len(parts))
	var prevPart *string
	for i := range parts {
		part := parts[i]
		isWs := isWhitespace(part)
		if isWs {
			if prevPart == nil {
				tokens = append(tokens, part)
			} else {
				// Append whitespace to the previous token
				last := tokens[len(tokens)-1]
				tokens[len(tokens)-1] = last + part
			}
		} else if prevPart != nil && isWhitespace(*prevPart) {
			last := tokens[len(tokens)-1]
			if last == *prevPart {
				tokens[len(tokens)-1] = last + part
			} else {
				tokens = append(tokens, *prevPart+part)
			}
		} else {
			tokens = append(tokens, part)
		}
		prevPart = &parts[i]
	}
	return tokens
}

func (d *WordDiffer) Equals(left, right string, opts *DiffOptions) bool {
	if opts != nil && opts.IgnoreCase {
		left = toLower(left)
		right = toLower(right)
	}
	return strings.TrimSpace(left) == strings.TrimSpace(right)
}

func (d *WordDiffer) Join(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}
	result := tokens[0]
	for i := 1; i < len(tokens); i++ {
		result += strings.TrimLeft(tokens[i], " \t\n\r")
	}
	return result
}

func (d *WordDiffer) PostProcess(changes []Change, opts *DiffOptions) []Change {
	if len(changes) == 0 {
		return changes
	}

	// Deduplicate whitespace between change objects
	var lastKeep *Change
	var insertion *Change
	var deletion *Change

	for i := range changes {
		c := &changes[i]
		if c.Added {
			insertion = c
		} else if c.Removed {
			deletion = c
		} else {
			if insertion != nil || deletion != nil {
				dedupeWhitespace(lastKeep, deletion, insertion, c)
			}
			lastKeep = c
			insertion = nil
			deletion = nil
		}
	}
	if insertion != nil || deletion != nil {
		dedupeWhitespace(lastKeep, deletion, insertion, nil)
	}
	return changes
}

func dedupeWhitespace(startKeep, deletion, insertion, endKeep *Change) {
	if deletion != nil && insertion != nil {
		oldWsPrefix := leadingWhitespace(deletion.Value)
		newWsPrefix := leadingWhitespace(insertion.Value)

		if startKeep != nil {
			commonPfx := commonPrefix(oldWsPrefix, newWsPrefix)
			startKeep.Value = replaceSuffix(startKeep.Value, newWsPrefix, commonPfx)
			deletion.Value = trimPrefix(deletion.Value, commonPfx)
			insertion.Value = trimPrefix(insertion.Value, commonPfx)
		}
		if endKeep != nil {
			oldWsSuffix := trailingWhitespace(deletion.Value)
			newWsSuffix := trailingWhitespace(insertion.Value)
			commonSfx := commonSuffix(oldWsSuffix, newWsSuffix)
			endKeep.Value = replacePrefix(endKeep.Value, newWsSuffix, commonSfx)
			deletion.Value = trimSuffix(deletion.Value, commonSfx)
			insertion.Value = trimSuffix(insertion.Value, commonSfx)
		}
	} else if insertion != nil {
		if startKeep != nil {
			ws := leadingWhitespace(insertion.Value)
			insertion.Value = insertion.Value[len(ws):]
		}
		if endKeep != nil {
			ws := leadingWhitespace(endKeep.Value)
			endKeep.Value = endKeep.Value[len(ws):]
		}
	} else if deletion != nil {
		if startKeep != nil && endKeep != nil {
			newWsFull := leadingWhitespace(endKeep.Value)
			delWsStart := leadingWhitespace(deletion.Value)

			newWsStart := commonPrefix(newWsFull, delWsStart)
			deletion.Value = trimPrefix(deletion.Value, newWsStart)

			delWsEnd := trailingWhitespace(deletion.Value)
			remaining := strings.TrimPrefix(newWsFull, newWsStart)
			newWsEnd := commonSuffix(remaining, delWsEnd)
			deletion.Value = trimSuffix(deletion.Value, newWsEnd)
			endKeep.Value = replacePrefix(endKeep.Value, newWsFull, newWsEnd)

			startKeep.Value = replaceSuffix(
				startKeep.Value,
				newWsFull,
				newWsFull[:len(newWsFull)-len(newWsEnd)],
			)
		} else if endKeep != nil {
			endKeepWsPrefix := leadingWhitespace(endKeep.Value)
			deletionWsSuffix := trailingWhitespace(deletion.Value)
			overlap := maximumOverlap(deletionWsSuffix, endKeepWsPrefix)
			deletion.Value = trimSuffix(deletion.Value, overlap)
		} else if startKeep != nil {
			startKeepWsSuffix := trailingWhitespace(startKeep.Value)
			deletionWsPrefix := leadingWhitespace(deletion.Value)
			overlap := maximumOverlap(startKeepWsSuffix, deletionWsPrefix)
			deletion.Value = trimPrefix(deletion.Value, overlap)
		}
	}
}

func isWhitespace(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return len(s) > 0
}

func leadingWhitespace(s string) string {
	for i, r := range s {
		if !unicode.IsSpace(r) {
			return s[:i]
		}
	}
	return s
}

func trailingWhitespace(s string) string {
	runes := []rune(s)
	for i := len(runes) - 1; i >= 0; i-- {
		if !unicode.IsSpace(runes[i]) {
			return string(runes[i+1:])
		}
	}
	return s
}

func commonPrefix(a, b string) string {
	ra := []rune(a)
	rb := []rune(b)
	n := len(ra)
	if len(rb) < n {
		n = len(rb)
	}
	for i := 0; i < n; i++ {
		if ra[i] != rb[i] {
			return string(ra[:i])
		}
	}
	return string(ra[:n])
}

func commonSuffix(a, b string) string {
	ra := []rune(a)
	rb := []rune(b)
	i := len(ra) - 1
	j := len(rb) - 1
	count := 0
	for i >= 0 && j >= 0 && ra[i] == rb[j] {
		i--
		j--
		count++
	}
	return string(ra[len(ra)-count:])
}

func maximumOverlap(a, b string) string {
	// Find the longest suffix of a that is a prefix of b
	ra := []rune(a)
	rb := []rune(b)
	maxLen := len(ra)
	if len(rb) < maxLen {
		maxLen = len(rb)
	}
	for l := maxLen; l > 0; l-- {
		match := true
		for i := 0; i < l; i++ {
			if ra[len(ra)-l+i] != rb[i] {
				match = false
				break
			}
		}
		if match {
			return string(ra[len(ra)-l:])
		}
	}
	return ""
}

func replaceSuffix(s, oldSuffix, newSuffix string) string {
	if strings.HasSuffix(s, oldSuffix) {
		return s[:len(s)-len(oldSuffix)] + newSuffix
	}
	return s
}

func replacePrefix(s, oldPrefix, newPrefix string) string {
	if strings.HasPrefix(s, oldPrefix) {
		return newPrefix + s[len(oldPrefix):]
	}
	return s
}

func trimPrefix(s, prefix string) string {
	if strings.HasPrefix(s, prefix) {
		return s[len(prefix):]
	}
	return s
}

func trimSuffix(s, suffix string) string {
	if suffix == "" {
		return s
	}
	if strings.HasSuffix(s, suffix) {
		return s[:len(s)-len(suffix)]
	}
	return s
}

// WordsWithSpaceDiffer diffs two strings word by word, treating whitespace as tokens.
type WordsWithSpaceDiffer struct {
	BaseDiffer
}

var wordsWithSpaceRegex = regexp.MustCompile(`(\r?\n)|[\p{L}\p{N}_\x{AD}\x{C0}-\x{D6}\x{D8}-\x{F6}\x{F8}-\x{2C6}\x{2C8}-\x{2D7}\x{2DE}-\x{2FF}\x{1E00}-\x{1EFF}]+|[^\S\n\r]+|[^\s\p{L}\p{N}_\x{AD}\x{C0}-\x{D6}\x{D8}-\x{F6}\x{F8}-\x{2C6}\x{2C8}-\x{2D7}\x{2DE}-\x{2FF}\x{1E00}-\x{1EFF}]`)

func (d *WordsWithSpaceDiffer) Tokenize(value string, opts *DiffOptions) []string {
	parts := wordsWithSpaceRegex.FindAllString(value, -1)
	if parts == nil {
		return []string{}
	}
	return parts
}

// DiffWords diffs two blocks of text word by word.
// Whitespace is ignored for comparison but preserved in output.
func DiffWords(oldStr, newStr string, opts *DiffOptions) []Change {
	return Diff(&WordDiffer{}, oldStr, newStr, opts)
}

// DiffWordsWithSpace diffs two blocks of text word by word,
// treating whitespace and newlines as separate tokens.
func DiffWordsWithSpace(oldStr, newStr string, opts *DiffOptions) []Change {
	return Diff(&WordsWithSpaceDiffer{}, oldStr, newStr, opts)
}
