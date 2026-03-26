package jsdiff

import "strings"

// LineDiffer diffs two strings line by line.
type LineDiffer struct {
	BaseDiffer
}

func (d *LineDiffer) Tokenize(value string, opts *DiffOptions) []string {
	return tokenizeLines(value, opts)
}

func (d *LineDiffer) Equals(left, right string, opts *DiffOptions) bool {
	if opts != nil && opts.IgnoreWhitespace {
		if !opts.NewlineIsToken || !strings.Contains(left, "\n") {
			left = strings.TrimSpace(left)
		}
		if !opts.NewlineIsToken || !strings.Contains(right, "\n") {
			right = strings.TrimSpace(right)
		}
	}
	return d.BaseDiffer.Equals(left, right, opts)
}

// tokenizeLines splits a string into line tokens, each including its trailing newline.
func tokenizeLines(value string, opts *DiffOptions) []string {
	if opts != nil && opts.StripTrailingCr {
		value = strings.ReplaceAll(value, "\r\n", "\n")
	}

	// Split on newlines, keeping the delimiter
	parts := splitKeepingSeparator(value, "\n")

	// Remove final empty token if string ends with newline
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}

	if opts != nil && opts.NewlineIsToken {
		return parts
	}

	// Merge content with its following newline separator
	result := make([]string, 0, len(parts))
	for i := 0; i < len(parts); i++ {
		line := parts[i]
		if i+1 < len(parts) && parts[i+1] == "\n" {
			line += "\n"
			i++
		} else if i+1 < len(parts) && parts[i+1] == "\r\n" {
			line += "\r\n"
			i++
		}
		result = append(result, line)
	}
	return result
}

// splitKeepingSeparator splits s by sep, keeping the separator as its own element.
func splitKeepingSeparator(s, sep string) []string {
	if s == "" {
		return []string{""}
	}

	var result []string
	for {
		idx := strings.Index(s, sep)
		if idx < 0 {
			result = append(result, s)
			break
		}
		// Check for \r\n
		crIdx := idx
		if crIdx > 0 && s[crIdx-1] == '\r' {
			result = append(result, s[:crIdx-1])
			result = append(result, s[crIdx-1:crIdx+len(sep)])
		} else {
			result = append(result, s[:idx])
			result = append(result, sep)
		}
		s = s[idx+len(sep):]
	}
	return result
}

// DiffLines diffs two blocks of text line by line.
func DiffLines(oldStr, newStr string, opts *DiffOptions) []Change {
	return Diff(&LineDiffer{}, oldStr, newStr, opts)
}

// DiffTrimmedLines diffs two blocks of text line by line, ignoring leading and trailing whitespace on each line.
func DiffTrimmedLines(oldStr, newStr string, opts *DiffOptions) []Change {
	if opts == nil {
		opts = &DiffOptions{}
	}
	opts.IgnoreWhitespace = true
	return Diff(&LineDiffer{}, oldStr, newStr, opts)
}
