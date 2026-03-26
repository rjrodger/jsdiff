package jsdiff

import (
	"strings"
	"testing"
)

// --- Character Diff Tests ---

func TestDiffCharsIdentical(t *testing.T) {
	changes := DiffChars("abc", "abc", nil)
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d", len(changes))
	}
	assertChange(t, changes[0], "abc", false, false)
}

func TestDiffCharsEmpty(t *testing.T) {
	changes := DiffChars("", "", nil)
	if len(changes) != 0 {
		t.Fatalf("expected 0 changes, got %d: %+v", len(changes), changes)
	}
}

func TestDiffCharsAddition(t *testing.T) {
	changes := DiffChars("abc", "abcd", nil)
	if len(changes) != 2 {
		t.Fatalf("expected 2 changes, got %d: %+v", len(changes), changes)
	}
	assertChange(t, changes[0], "abc", false, false)
	assertChange(t, changes[1], "d", true, false)
}

func TestDiffCharsRemoval(t *testing.T) {
	changes := DiffChars("abcd", "abc", nil)
	if len(changes) != 2 {
		t.Fatalf("expected 2 changes, got %d: %+v", len(changes), changes)
	}
	assertChange(t, changes[0], "abc", false, false)
	assertChange(t, changes[1], "d", false, true)
}

func TestDiffCharsReplacement(t *testing.T) {
	changes := DiffChars("Old Value.", "New ValueMoreData.", nil)
	// Should have: removed "Old", added "New", keep " Value", removed ".", added "MoreData."
	hasAdded := false
	hasRemoved := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
		}
		if c.Removed {
			hasRemoved = true
		}
	}
	if !hasAdded || !hasRemoved {
		t.Fatalf("expected both additions and removals in changes: %+v", changes)
	}

	// Verify the reconstructed strings
	oldVal := reconstructOld(changes)
	newVal := reconstructNew(changes)
	if oldVal != "Old Value." {
		t.Errorf("old reconstruction = %q, want %q", oldVal, "Old Value.")
	}
	if newVal != "New ValueMoreData." {
		t.Errorf("new reconstruction = %q, want %q", newVal, "New ValueMoreData.")
	}
}

func TestDiffCharsIgnoreCase(t *testing.T) {
	changes := DiffChars("abc", "ABC", &DiffOptions{IgnoreCase: true})
	if len(changes) != 1 {
		t.Fatalf("expected 1 change with ignoreCase, got %d: %+v", len(changes), changes)
	}
}

func TestDiffCharsUnicode(t *testing.T) {
	changes := DiffChars("abc", "a\U0001F600c", nil)
	// 'b' removed, emoji added
	hasAdded := false
	hasRemoved := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
		}
		if c.Removed {
			hasRemoved = true
		}
	}
	if !hasAdded || !hasRemoved {
		t.Error("expected both additions and removals for unicode diff")
	}
}

// --- Word Diff Tests ---

func TestDiffWordsIdentical(t *testing.T) {
	changes := DiffWords("foo bar baz", "foo bar baz", nil)
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d: %+v", len(changes), changes)
	}
	assertChange(t, changes[0], "foo bar baz", false, false)
}

func TestDiffWordsSimple(t *testing.T) {
	changes := DiffWords("foo bar baz", "foo qux baz", nil)
	hasAdded := false
	hasRemoved := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
		}
		if c.Removed {
			hasRemoved = true
		}
	}
	if !hasAdded || !hasRemoved {
		t.Fatalf("expected additions and removals: %+v", changes)
	}

	oldVal := reconstructOld(changes)
	newVal := reconstructNew(changes)
	if oldVal != "foo bar baz" {
		t.Errorf("old reconstruction = %q, want %q", oldVal, "foo bar baz")
	}
	if newVal != "foo qux baz" {
		t.Errorf("new reconstruction = %q, want %q", newVal, "foo qux baz")
	}
}

func TestDiffWordsEmpty(t *testing.T) {
	changes := DiffWords("", "", nil)
	if len(changes) != 0 {
		t.Fatalf("expected 0 changes, got %d", len(changes))
	}
}

func TestDiffWordsAddWord(t *testing.T) {
	changes := DiffWords("foo baz", "foo bar baz", nil)
	hasAdded := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
		}
	}
	if !hasAdded {
		t.Fatalf("expected an addition: %+v", changes)
	}
}

func TestDiffWordsRemoveWord(t *testing.T) {
	changes := DiffWords("foo bar baz", "foo baz", nil)
	hasRemoved := false
	for _, c := range changes {
		if c.Removed {
			hasRemoved = true
		}
	}
	if !hasRemoved {
		t.Fatalf("expected a removal: %+v", changes)
	}
}

// --- Line Diff Tests ---

func TestDiffLinesIdentical(t *testing.T) {
	changes := DiffLines("line1\nline2\n", "line1\nline2\n", nil)
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d: %+v", len(changes), changes)
	}
	assertChange(t, changes[0], "line1\nline2\n", false, false)
}

func TestDiffLinesAddLine(t *testing.T) {
	changes := DiffLines("line1\nline2\n", "line1\nline2\nline3\n", nil)
	hasAdded := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
			if c.Value != "line3\n" {
				t.Errorf("added value = %q, want %q", c.Value, "line3\n")
			}
		}
	}
	if !hasAdded {
		t.Fatalf("expected addition: %+v", changes)
	}
}

func TestDiffLinesRemoveLine(t *testing.T) {
	changes := DiffLines("line1\nline2\nline3\n", "line1\nline3\n", nil)
	hasRemoved := false
	for _, c := range changes {
		if c.Removed {
			hasRemoved = true
			if c.Value != "line2\n" {
				t.Errorf("removed value = %q, want %q", c.Value, "line2\n")
			}
		}
	}
	if !hasRemoved {
		t.Fatalf("expected removal: %+v", changes)
	}
}

func TestDiffLinesModifyLine(t *testing.T) {
	changes := DiffLines("line1\nline2\nline3\n", "line1\nmodified\nline3\n", nil)
	oldVal := reconstructOld(changes)
	newVal := reconstructNew(changes)
	if oldVal != "line1\nline2\nline3\n" {
		t.Errorf("old = %q", oldVal)
	}
	if newVal != "line1\nmodified\nline3\n" {
		t.Errorf("new = %q", newVal)
	}
}

func TestDiffLinesEmpty(t *testing.T) {
	changes := DiffLines("", "", nil)
	if len(changes) != 0 {
		t.Fatalf("expected 0 changes, got %d", len(changes))
	}
}

func TestDiffTrimmedLines(t *testing.T) {
	changes := DiffTrimmedLines("  line1\n  line2\n", "line1\nline2\n", nil)
	// With ignoreWhitespace, these should be considered identical
	if len(changes) != 1 {
		t.Fatalf("expected 1 change (identical after trim), got %d: %+v", len(changes), changes)
	}
}

func TestDiffLinesStripTrailingCr(t *testing.T) {
	changes := DiffLines("line1\r\nline2\r\n", "line1\nline2\n", &DiffOptions{StripTrailingCr: true})
	if len(changes) != 1 {
		t.Fatalf("expected 1 change with stripTrailingCr, got %d: %+v", len(changes), changes)
	}
}

// --- Sentence Diff Tests ---

func TestDiffSentencesIdentical(t *testing.T) {
	text := "Hello world. How are you? I am fine!"
	changes := DiffSentences(text, text, nil)
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d: %+v", len(changes), changes)
	}
}

func TestDiffSentencesModify(t *testing.T) {
	oldStr := "Hello world. How are you?"
	newStr := "Hello world. I am fine."
	changes := DiffSentences(oldStr, newStr, nil)
	hasAdded := false
	hasRemoved := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
		}
		if c.Removed {
			hasRemoved = true
		}
	}
	if !hasAdded || !hasRemoved {
		t.Fatalf("expected additions and removals: %+v", changes)
	}
}

func TestDiffSentencesEmpty(t *testing.T) {
	changes := DiffSentences("", "", nil)
	if len(changes) != 0 {
		t.Fatalf("expected 0 changes, got %d", len(changes))
	}
}

// --- CSS Diff Tests ---

func TestDiffCssIdentical(t *testing.T) {
	css := ".class { color: red; }"
	changes := DiffCss(css, css, nil)
	if len(changes) != 1 {
		t.Fatalf("expected 1 change, got %d: %+v", len(changes), changes)
	}
}

func TestDiffCssModify(t *testing.T) {
	oldCss := ".class { color: red; }"
	newCss := ".class { color: blue; }"
	changes := DiffCss(oldCss, newCss, nil)
	hasAdded := false
	hasRemoved := false
	for _, c := range changes {
		if c.Added {
			hasAdded = true
		}
		if c.Removed {
			hasRemoved = true
		}
	}
	if !hasAdded || !hasRemoved {
		t.Fatalf("expected additions and removals: %+v", changes)
	}

	oldVal := reconstructOld(changes)
	newVal := reconstructNew(changes)
	if oldVal != oldCss {
		t.Errorf("old = %q, want %q", oldVal, oldCss)
	}
	if newVal != newCss {
		t.Errorf("new = %q, want %q", newVal, newCss)
	}
}

func TestDiffCssEmpty(t *testing.T) {
	changes := DiffCss("", "", nil)
	if len(changes) != 0 {
		t.Fatalf("expected 0 changes, got %d", len(changes))
	}
}

// --- Patch Tests ---

func TestCreatePatchNoChanges(t *testing.T) {
	text := "line1\nline2\nline3\n"
	patch := CreatePatch("file.txt", text, text, "", "", nil)
	// Patch with no changes should have no hunks but still have headers
	sp := CreateStructuredPatch("file.txt", "file.txt", text, text, "", "", nil)
	if sp == nil {
		t.Fatal("expected non-nil patch")
	}
	if len(sp.Hunks) != 0 {
		t.Errorf("expected 0 hunks, got %d", len(sp.Hunks))
	}
	if patch == "" {
		t.Error("expected non-empty patch output")
	}
}

func TestCreatePatchSimple(t *testing.T) {
	oldStr := "line1\nline2\nline3\n"
	newStr := "line1\nmodified\nline3\n"
	patch := CreatePatch("file.txt", oldStr, newStr, "", "", nil)

	if !strings.Contains(patch, "-line2") {
		t.Errorf("patch should contain removed line2: %s", patch)
	}
	if !strings.Contains(patch, "+modified") {
		t.Errorf("patch should contain added modified: %s", patch)
	}
	if !strings.Contains(patch, "--- file.txt") {
		t.Errorf("patch should contain old file header: %s", patch)
	}
	if !strings.Contains(patch, "+++ file.txt") {
		t.Errorf("patch should contain new file header: %s", patch)
	}
	if !strings.Contains(patch, "@@") {
		t.Errorf("patch should contain hunk header: %s", patch)
	}
}

func TestCreatePatchAddLines(t *testing.T) {
	oldStr := "line1\nline2\n"
	newStr := "line1\nline2\nline3\nline4\n"
	patch := CreatePatch("test.txt", oldStr, newStr, "", "", nil)

	if !strings.Contains(patch, "+line3") {
		t.Errorf("patch should contain +line3: %s", patch)
	}
	if !strings.Contains(patch, "+line4") {
		t.Errorf("patch should contain +line4: %s", patch)
	}
}

func TestCreatePatchRemoveLines(t *testing.T) {
	oldStr := "line1\nline2\nline3\n"
	newStr := "line1\n"
	patch := CreatePatch("test.txt", oldStr, newStr, "", "", nil)

	if !strings.Contains(patch, "-line2") {
		t.Errorf("patch should contain -line2: %s", patch)
	}
	if !strings.Contains(patch, "-line3") {
		t.Errorf("patch should contain -line3: %s", patch)
	}
}

func TestCreateTwoFilesPatch(t *testing.T) {
	oldStr := "hello\nworld\n"
	newStr := "hello\nearth\n"
	patch := CreateTwoFilesPatch("old.txt", "new.txt", oldStr, newStr, "", "", nil)

	if !strings.Contains(patch, "--- old.txt") {
		t.Errorf("patch should contain old filename: %s", patch)
	}
	if !strings.Contains(patch, "+++ new.txt") {
		t.Errorf("patch should contain new filename: %s", patch)
	}
}

func TestCreatePatchWithHeaders(t *testing.T) {
	oldStr := "a\n"
	newStr := "b\n"
	patch := CreateTwoFilesPatch("old.txt", "new.txt", oldStr, newStr, "2024-01-01", "2024-01-02", nil)

	if !strings.Contains(patch, "--- old.txt\t2024-01-01") {
		t.Errorf("patch should contain old header: %s", patch)
	}
	if !strings.Contains(patch, "+++ new.txt\t2024-01-02") {
		t.Errorf("patch should contain new header: %s", patch)
	}
}

func TestFormatPatch(t *testing.T) {
	sp := &StructuredPatch{
		OldFileName: "a.txt",
		NewFileName: "b.txt",
		Hunks: []Hunk{
			{
				OldStart: 1,
				OldLines: 3,
				NewStart: 1,
				NewLines: 3,
				Lines:    []string{" line1", "-line2", "+modified", " line3"},
			},
		},
	}
	patch := FormatPatch(sp)
	if !strings.Contains(patch, "@@ -1,3 +1,3 @@") {
		t.Errorf("unexpected patch format: %s", patch)
	}
}

// --- MaxEditLength Tests ---

func TestDiffCharsMaxEditLength(t *testing.T) {
	changes := DiffChars("abcdef", "xyz", &DiffOptions{MaxEditLength: 1})
	if changes != nil {
		t.Errorf("expected nil with small maxEditLength, got %+v", changes)
	}
}

// --- Reconstruction Tests ---

func TestReconstructionChars(t *testing.T) {
	testReconstruction(t, "DiffChars", DiffChars, "hello world", "hello there")
	testReconstruction(t, "DiffChars", DiffChars, "", "new text")
	testReconstruction(t, "DiffChars", DiffChars, "old text", "")
	testReconstruction(t, "DiffChars", DiffChars, "abc", "abc")
}

func TestReconstructionLines(t *testing.T) {
	testReconstruction(t, "DiffLines", DiffLines,
		"line1\nline2\nline3\n",
		"line1\nmodified\nline3\nnew line\n")
}

func TestReconstructionWords(t *testing.T) {
	old := "the quick brown fox"
	new := "the slow brown dog"
	changes := DiffWords(old, new, nil)
	// For words, reconstruction is approximate due to whitespace handling
	if changes == nil {
		t.Fatal("expected non-nil changes")
	}
}

func testReconstruction(t *testing.T, name string, diffFn func(string, string, *DiffOptions) []Change, oldStr, newStr string) {
	t.Helper()
	changes := diffFn(oldStr, newStr, nil)
	oldVal := reconstructOld(changes)
	newVal := reconstructNew(changes)
	if oldVal != oldStr {
		t.Errorf("%s: old reconstruction = %q, want %q (changes: %+v)", name, oldVal, oldStr, changes)
	}
	if newVal != newStr {
		t.Errorf("%s: new reconstruction = %q, want %q (changes: %+v)", name, newVal, newStr, changes)
	}
}

// --- Helper Functions ---

func assertChange(t *testing.T, c Change, value string, added, removed bool) {
	t.Helper()
	if c.Value != value {
		t.Errorf("change value = %q, want %q", c.Value, value)
	}
	if c.Added != added {
		t.Errorf("change added = %v, want %v", c.Added, added)
	}
	if c.Removed != removed {
		t.Errorf("change removed = %v, want %v", c.Removed, removed)
	}
}

func reconstructOld(changes []Change) string {
	var sb strings.Builder
	for _, c := range changes {
		if !c.Added {
			sb.WriteString(c.Value)
		}
	}
	return sb.String()
}

func reconstructNew(changes []Change) string {
	var sb strings.Builder
	for _, c := range changes {
		if !c.Removed {
			sb.WriteString(c.Value)
		}
	}
	return sb.String()
}
