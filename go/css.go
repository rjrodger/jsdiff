package jsdiff

import "regexp"

// CssDiffer diffs two blocks of CSS, splitting on CSS-meaningful tokens.
type CssDiffer struct {
	BaseDiffer
}

var cssSplitRegex = regexp.MustCompile(`([{}:;,]|\s+)`)

func (d *CssDiffer) Tokenize(value string, opts *DiffOptions) []string {
	// Split but keep the separators (like JS string.split with capture group)
	indices := cssSplitRegex.FindAllStringIndex(value, -1)
	if indices == nil {
		return []string{value}
	}

	var result []string
	prev := 0
	for _, idx := range indices {
		if prev < idx[0] {
			result = append(result, value[prev:idx[0]])
		}
		result = append(result, value[idx[0]:idx[1]])
		prev = idx[1]
	}
	if prev < len(value) {
		result = append(result, value[prev:])
	}
	return result
}

// DiffCss diffs two blocks of CSS text.
func DiffCss(oldStr, newStr string, opts *DiffOptions) []Change {
	return Diff(&CssDiffer{}, oldStr, newStr, opts)
}
