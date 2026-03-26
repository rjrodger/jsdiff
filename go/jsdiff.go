// Package jsdiff provides text differencing functions based on Myers' O(ND)
// difference algorithm. It is a Go port of the JavaScript jsdiff library.
package jsdiff

// Change represents a single change in a diff result.
type Change struct {
	Value   string
	Added   bool
	Removed bool
	Count   int
}

// DiffOptions configures the behavior of diff functions.
type DiffOptions struct {
	IgnoreCase     bool
	MaxEditLength  int
	IgnoreWhitespace bool
	StripTrailingCr  bool
	NewlineIsToken   bool
}

// Differ defines the interface that all diff implementations must satisfy.
// Tokenize splits a string into tokens for comparison.
// Join reassembles tokens into a string.
// Equals compares two tokens for equality.
type Differ interface {
	Tokenize(value string, opts *DiffOptions) []string
	Join(tokens []string) string
	Equals(left, right string, opts *DiffOptions) bool
	RemoveEmpty(tokens []string) []string
	PostProcess(changes []Change, opts *DiffOptions) []Change
	UseLongestToken() bool
}

// BaseDiffer provides default implementations for the Differ interface.
type BaseDiffer struct{}

func (b *BaseDiffer) Tokenize(value string, opts *DiffOptions) []string {
	// Default: split into Unicode code points
	runes := []rune(value)
	result := make([]string, len(runes))
	for i, r := range runes {
		result[i] = string(r)
	}
	return result
}

func (b *BaseDiffer) Join(tokens []string) string {
	result := ""
	for _, t := range tokens {
		result += t
	}
	return result
}

func (b *BaseDiffer) Equals(left, right string, opts *DiffOptions) bool {
	if opts != nil && opts.IgnoreCase {
		return toLower(left) == toLower(right)
	}
	return left == right
}

func (b *BaseDiffer) RemoveEmpty(tokens []string) []string {
	result := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if t != "" {
			result = append(result, t)
		}
	}
	return result
}

func (b *BaseDiffer) PostProcess(changes []Change, opts *DiffOptions) []Change {
	return changes
}

func (b *BaseDiffer) UseLongestToken() bool {
	return false
}

// draftChange is an internal linked-list node used during the diff algorithm.
type draftChange struct {
	added             bool
	removed           bool
	count             int
	previousComponent *draftChange
}

// path represents a position on the edit graph.
type path struct {
	oldPos        int
	lastComponent *draftChange
}

// Diff computes the diff between oldStr and newStr using the provided Differ.
func Diff(d Differ, oldStr, newStr string, opts *DiffOptions) []Change {
	if opts == nil {
		opts = &DiffOptions{}
	}

	oldTokens := d.RemoveEmpty(d.Tokenize(oldStr, opts))
	newTokens := d.RemoveEmpty(d.Tokenize(newStr, opts))

	newLen := len(newTokens)
	oldLen := len(oldTokens)

	maxEditLength := newLen + oldLen
	if opts.MaxEditLength > 0 && opts.MaxEditLength < maxEditLength {
		maxEditLength = opts.MaxEditLength
	}

	// bestPath is a sparse map from diagonal index to path
	bestPath := map[int]*path{
		0: {oldPos: -1, lastComponent: nil},
	}

	// Seed editLength = 0
	newPos := extractCommon(d, bestPath[0], newTokens, oldTokens, 0, opts)
	if bestPath[0].oldPos+1 >= oldLen && newPos+1 >= newLen {
		changes := buildValues(d, bestPath[0].lastComponent, newTokens, oldTokens)
		return d.PostProcess(changes, opts)
	}

	minDiag := -(newLen + oldLen)
	maxDiag := newLen + oldLen

	for editLength := 1; editLength <= maxEditLength; editLength++ {
		for diag := max(-editLength, minDiag); diag <= min(editLength, maxDiag); diag += 2 {
			var basePath *path

			removePath := bestPath[diag-1]
			addPath := bestPath[diag+1]

			if removePath != nil {
				delete(bestPath, diag-1)
			}

			canAdd := false
			if addPath != nil {
				addPathNewPos := addPath.oldPos - diag
				canAdd = addPathNewPos >= 0 && addPathNewPos < newLen
			}

			canRemove := removePath != nil && removePath.oldPos+1 < oldLen
			if !canAdd && !canRemove {
				delete(bestPath, diag)
				continue
			}

			if !canRemove || (canAdd && removePath.oldPos < addPath.oldPos) {
				basePath = addToPath(addPath, true, false, 0)
			} else {
				basePath = addToPath(removePath, false, true, 1)
			}

			newPos = extractCommon(d, basePath, newTokens, oldTokens, diag, opts)

			if basePath.oldPos+1 >= oldLen && newPos+1 >= newLen {
				changes := buildValues(d, basePath.lastComponent, newTokens, oldTokens)
				return d.PostProcess(changes, opts)
			}

			bestPath[diag] = basePath

			if basePath.oldPos+1 >= oldLen {
				maxDiag = min(maxDiag, diag-1)
			}
			if newPos+1 >= newLen {
				minDiag = max(minDiag, diag+1)
			}
		}
	}

	return nil
}

func addToPath(p *path, added, removed bool, oldPosInc int) *path {
	last := p.lastComponent
	if last != nil && last.added == added && last.removed == removed {
		return &path{
			oldPos: p.oldPos + oldPosInc,
			lastComponent: &draftChange{
				count:             last.count + 1,
				added:             added,
				removed:           removed,
				previousComponent: last.previousComponent,
			},
		}
	}
	return &path{
		oldPos: p.oldPos + oldPosInc,
		lastComponent: &draftChange{
			count:             1,
			added:             added,
			removed:           removed,
			previousComponent: last,
		},
	}
}

func extractCommon(d Differ, basePath *path, newTokens, oldTokens []string, diag int, opts *DiffOptions) int {
	newLen := len(newTokens)
	oldLen := len(oldTokens)
	oldPos := basePath.oldPos
	newPos := oldPos - diag
	commonCount := 0

	for newPos+1 < newLen && oldPos+1 < oldLen && d.Equals(oldTokens[oldPos+1], newTokens[newPos+1], opts) {
		newPos++
		oldPos++
		commonCount++
	}

	if commonCount > 0 {
		basePath.lastComponent = &draftChange{
			count:             commonCount,
			added:             false,
			removed:           false,
			previousComponent: basePath.lastComponent,
		}
	}

	basePath.oldPos = oldPos
	return newPos
}

func buildValues(d Differ, lastComponent *draftChange, newTokens, oldTokens []string) []Change {
	var components []*draftChange
	for lastComponent != nil {
		components = append(components, lastComponent)
		lastComponent = lastComponent.previousComponent
	}

	// Reverse
	for i, j := 0, len(components)-1; i < j; i, j = i+1, j-1 {
		components[i], components[j] = components[j], components[i]
	}

	changes := make([]Change, 0, len(components))
	newPos := 0
	oldPos := 0

	for _, comp := range components {
		if !comp.removed {
			if !comp.added && d.UseLongestToken() {
				tokens := make([]string, comp.count)
				copy(tokens, newTokens[newPos:newPos+comp.count])
				for i := range tokens {
					oldVal := oldTokens[oldPos+i]
					if len([]rune(oldVal)) > len([]rune(tokens[i])) {
						tokens[i] = oldVal
					}
				}
				changes = append(changes, Change{
					Value:   d.Join(tokens),
					Added:   false,
					Removed: false,
					Count:   comp.count,
				})
			} else {
				changes = append(changes, Change{
					Value:   d.Join(newTokens[newPos : newPos+comp.count]),
					Added:   comp.added,
					Removed: false,
					Count:   comp.count,
				})
			}
			newPos += comp.count
			if !comp.added {
				oldPos += comp.count
			}
		} else {
			changes = append(changes, Change{
				Value:   d.Join(oldTokens[oldPos : oldPos+comp.count]),
				Added:   false,
				Removed: true,
				Count:   comp.count,
			})
			oldPos += comp.count
		}
	}

	return changes
}

func toLower(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			runes[i] = r + ('a' - 'A')
		}
	}
	return string(runes)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
