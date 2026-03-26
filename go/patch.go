package jsdiff

import (
	"fmt"
	"strings"
)

// Hunk represents a single hunk in a unified diff patch.
type Hunk struct {
	OldStart int
	OldLines int
	NewStart int
	NewLines int
	Lines    []string
}

// StructuredPatch represents a parsed/created unified diff patch.
type StructuredPatch struct {
	OldFileName string
	NewFileName string
	OldHeader   string
	NewHeader   string
	Hunks       []Hunk
}

// PatchOptions configures patch creation.
type PatchOptions struct {
	Context          int
	IgnoreWhitespace bool
	StripTrailingCr  bool
}

// CreateStructuredPatch creates a structured patch object from two strings.
func CreateStructuredPatch(oldFileName, newFileName, oldStr, newStr, oldHeader, newHeader string, opts *PatchOptions) *StructuredPatch {
	if opts == nil {
		opts = &PatchOptions{}
	}
	if opts.Context == 0 {
		opts.Context = 4
	}

	diffOpts := &DiffOptions{
		IgnoreWhitespace: opts.IgnoreWhitespace,
		StripTrailingCr:  opts.StripTrailingCr,
	}

	diff := DiffLines(oldStr, newStr, diffOpts)
	if diff == nil {
		return nil
	}

	// Append empty sentinel
	diff = append(diff, Change{Value: ""})

	context := opts.Context

	var hunks []Hunk
	oldRangeStart := 0
	newRangeStart := 0
	var curRange []string
	oldLine := 1
	newLine := 1

	for i := 0; i < len(diff); i++ {
		current := diff[i]
		lines := splitPatchLines(current.Value)

		if current.Added || current.Removed {
			if oldRangeStart == 0 {
				oldRangeStart = oldLine
				newRangeStart = newLine
				if i > 0 {
					prev := diff[i-1]
					prevLines := splitPatchLines(prev.Value)
					if context > 0 && len(prevLines) > 0 {
						start := len(prevLines) - context
						if start < 0 {
							start = 0
						}
						ctxLines := prevLines[start:]
						for _, l := range ctxLines {
							curRange = append(curRange, " "+l)
						}
						oldRangeStart -= len(ctxLines)
						newRangeStart -= len(ctxLines)
					}
				}
			}

			prefix := "+"
			if current.Removed {
				prefix = "-"
			}
			for _, line := range lines {
				curRange = append(curRange, prefix+line)
			}

			if current.Added {
				newLine += len(lines)
			} else {
				oldLine += len(lines)
			}
		} else {
			if oldRangeStart > 0 {
				if len(lines) <= context*2 && i < len(diff)-2 {
					// Overlapping
					for _, l := range lines {
						curRange = append(curRange, " "+l)
					}
				} else {
					contextSize := len(lines)
					if contextSize > context {
						contextSize = context
					}
					for j := 0; j < contextSize; j++ {
						curRange = append(curRange, " "+lines[j])
					}

					hunk := Hunk{
						OldStart: oldRangeStart,
						OldLines: oldLine - oldRangeStart + contextSize,
						NewStart: newRangeStart,
						NewLines: newLine - newRangeStart + contextSize,
						Lines:    curRange,
					}
					hunks = append(hunks, hunk)

					oldRangeStart = 0
					newRangeStart = 0
					curRange = nil
				}
			}
			oldLine += len(lines)
			newLine += len(lines)
		}
	}

	// Strip trailing newlines from hunk lines and add "no newline" markers
	for h := range hunks {
		for i := range hunks[h].Lines {
			if strings.HasSuffix(hunks[h].Lines[i], "\n") {
				hunks[h].Lines[i] = hunks[h].Lines[i][:len(hunks[h].Lines[i])-1]
			} else {
				// Insert "no newline at end of file" after this line
				newLines := make([]string, 0, len(hunks[h].Lines)+1)
				newLines = append(newLines, hunks[h].Lines[:i+1]...)
				newLines = append(newLines, `\ No newline at end of file`)
				newLines = append(newLines, hunks[h].Lines[i+1:]...)
				hunks[h].Lines = newLines
				break
			}
		}
	}

	return &StructuredPatch{
		OldFileName: oldFileName,
		NewFileName: newFileName,
		OldHeader:   oldHeader,
		NewHeader:   newHeader,
		Hunks:       hunks,
	}
}

// FormatPatch formats a StructuredPatch as a unified diff string.
func FormatPatch(patch *StructuredPatch) string {
	if patch == nil {
		return ""
	}

	var lines []string

	if patch.OldFileName == patch.NewFileName {
		lines = append(lines, "Index: "+patch.OldFileName)
	}
	lines = append(lines, "===================================================================")

	oldHeader := patch.OldFileName
	if patch.OldHeader != "" {
		oldHeader += "\t" + patch.OldHeader
	}
	newHeader := patch.NewFileName
	if patch.NewHeader != "" {
		newHeader += "\t" + patch.NewHeader
	}
	lines = append(lines, "--- "+oldHeader)
	lines = append(lines, "+++ "+newHeader)

	for _, hunk := range patch.Hunks {
		oldStart := hunk.OldStart
		newStart := hunk.NewStart
		if hunk.OldLines == 0 {
			oldStart--
		}
		if hunk.NewLines == 0 {
			newStart--
		}
		lines = append(lines, fmt.Sprintf("@@ -%d,%d +%d,%d @@",
			oldStart, hunk.OldLines, newStart, hunk.NewLines))
		lines = append(lines, hunk.Lines...)
	}

	return strings.Join(lines, "\n") + "\n"
}

// CreateTwoFilesPatch creates a unified diff patch string.
func CreateTwoFilesPatch(oldFileName, newFileName, oldStr, newStr, oldHeader, newHeader string, opts *PatchOptions) string {
	patch := CreateStructuredPatch(oldFileName, newFileName, oldStr, newStr, oldHeader, newHeader, opts)
	if patch == nil {
		return ""
	}
	return FormatPatch(patch)
}

// CreatePatch creates a unified diff patch string for a single file.
func CreatePatch(fileName, oldStr, newStr, oldHeader, newHeader string, opts *PatchOptions) string {
	return CreateTwoFilesPatch(fileName, fileName, oldStr, newStr, oldHeader, newHeader, opts)
}

// splitPatchLines splits text into lines, each with its trailing newline where present.
func splitPatchLines(text string) []string {
	if text == "" {
		return nil
	}
	hasTrailingNl := strings.HasSuffix(text, "\n")
	parts := strings.Split(text, "\n")

	if hasTrailingNl {
		// Remove the empty last element from the split
		parts = parts[:len(parts)-1]
		// Add newlines back
		for i := range parts {
			parts[i] = parts[i] + "\n"
		}
	} else {
		// Add newlines to all but the last
		for i := 0; i < len(parts)-1; i++ {
			parts[i] = parts[i] + "\n"
		}
	}

	return parts
}
