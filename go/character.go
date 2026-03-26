package jsdiff

// CharacterDiffer diffs two strings character by character.
// Each Unicode code point is treated as a single token.
type CharacterDiffer struct {
	BaseDiffer
}

// DiffChars diffs two blocks of text, treating each Unicode code point as a token.
func DiffChars(oldStr, newStr string, opts *DiffOptions) []Change {
	return Diff(&CharacterDiffer{}, oldStr, newStr, opts)
}
