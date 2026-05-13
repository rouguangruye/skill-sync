package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	difflib "github.com/sergi/go-diff/diffmatchpatch"
)

var (
	addStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	removeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	headerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

type FileDiff struct {
	RelPath   string
	Status    string // "modified", "added", "deleted"
	OldContent string
	NewContent string
}

func CompareSkillDirs(srcDir, dstDir string) ([]FileDiff, error) {
	srcFiles, err := collectFiles(srcDir)
	if err != nil {
		return nil, err
	}
	dstFiles, err := collectFiles(dstDir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	allFiles := make(map[string]bool)
	for f := range srcFiles {
		allFiles[f] = true
	}
	for f := range dstFiles {
		allFiles[f] = true
	}

	var diffs []FileDiff
	for f := range allFiles {
		srcContent, hasSrc := srcFiles[f]
		dstContent, hasDst := dstFiles[f]

		if hasSrc && !hasDst {
			diffs = append(diffs, FileDiff{
				RelPath:    f,
				Status:     "added",
				NewContent: srcContent,
			})
		} else if !hasSrc && hasDst {
			diffs = append(diffs, FileDiff{
				RelPath:    f,
				Status:     "deleted",
				OldContent: dstContent,
			})
		} else if srcContent != dstContent {
			diffs = append(diffs, FileDiff{
				RelPath:    f,
				Status:     "modified",
				OldContent: dstContent,
				NewContent: srcContent,
			})
		}
	}
	return diffs, nil
}

func HasDifferences(srcDir, dstDir string) (bool, error) {
	diffs, err := CompareSkillDirs(srcDir, dstDir)
	if err != nil {
		return false, err
	}
	return len(diffs) > 0, nil
}

func FormatDiff(diffs []FileDiff) string {
	if len(diffs) == 0 {
		return dimStyle.Render("  No differences")
	}

	var sb strings.Builder
	for _, d := range diffs {
		switch d.Status {
		case "added":
			sb.WriteString(headerStyle.Render(fmt.Sprintf("  + %s (new file)", d.RelPath)))
			sb.WriteByte('\n')
			for _, line := range strings.Split(d.NewContent, "\n") {
				sb.WriteString(addStyle.Render(fmt.Sprintf("    + %s", line)))
				sb.WriteByte('\n')
			}
		case "deleted":
			sb.WriteString(headerStyle.Render(fmt.Sprintf("  - %s (deleted)", d.RelPath)))
			sb.WriteByte('\n')
			for _, line := range strings.Split(d.OldContent, "\n") {
				sb.WriteString(removeStyle.Render(fmt.Sprintf("    - %s", line)))
				sb.WriteByte('\n')
			}
		case "modified":
			sb.WriteString(headerStyle.Render(fmt.Sprintf("  ~ %s", d.RelPath)))
			sb.WriteByte('\n')
			sb.WriteString(renderUnifiedDiff(d.OldContent, d.NewContent))
		}
	}
	return sb.String()
}

func renderUnifiedDiff(oldText, newText string) string {
	dmp := difflib.New()

	chars1, chars2, lineArray := dmp.DiffLinesToChars(oldText, newText)
	lineDiffs := dmp.DiffMain(chars1, chars2, false)
	lineDiffs = dmp.DiffCharsToLines(lineDiffs, lineArray)

	type lineEntry struct {
		op   difflib.Operation
		text string
	}

	var entries []lineEntry
	for _, d := range lineDiffs {
		lines := strings.Split(d.Text, "\n")
		for i, l := range lines {
			if i == len(lines)-1 && l == "" {
				continue
			}
			entries = append(entries, lineEntry{op: d.Type, text: l})
		}
	}

	if len(entries) == 0 {
		return ""
	}

	const contextSize = 3

	show := make([]bool, len(entries))
	for i, e := range entries {
		if e.op != difflib.DiffEqual {
			for j := i - contextSize; j <= i+contextSize; j++ {
				if j >= 0 && j < len(entries) {
					show[j] = true
				}
			}
		}
	}

	var sb strings.Builder
	oldLine, newLine := 1, 1
	inHunk := false
	var hunkOldStart, hunkNewStart, hunkOldCount, hunkNewCount int
	var hunkEntries []lineEntry

	flushHunk := func() {
		if len(hunkEntries) == 0 {
			return
		}
		sb.WriteString(dimStyle.Render(fmt.Sprintf("    @@ -%d,%d +%d,%d @@", hunkOldStart, hunkOldCount, hunkNewStart, hunkNewCount)))
		sb.WriteByte('\n')
		for _, e := range hunkEntries {
			switch e.op {
			case difflib.DiffEqual:
				sb.WriteString(dimStyle.Render(fmt.Sprintf("      %s", e.text)))
			case difflib.DiffDelete:
				sb.WriteString(removeStyle.Render(fmt.Sprintf("    - %s", e.text)))
			case difflib.DiffInsert:
				sb.WriteString(addStyle.Render(fmt.Sprintf("    + %s", e.text)))
			}
			sb.WriteByte('\n')
		}
	}

	for i, e := range entries {
		if show[i] {
			if !inHunk {
				if len(hunkEntries) > 0 {
					flushHunk()
					hunkEntries = nil
				}
				hunkOldStart = oldLine
				hunkNewStart = newLine
				hunkOldCount = 0
				hunkNewCount = 0
				inHunk = true
			}
			hunkEntries = append(hunkEntries, e)
			switch e.op {
			case difflib.DiffEqual:
				hunkOldCount++
				hunkNewCount++
			case difflib.DiffDelete:
				hunkOldCount++
			case difflib.DiffInsert:
				hunkNewCount++
			}
		} else if inHunk {
			inHunk = false
		}

		switch e.op {
		case difflib.DiffEqual:
			oldLine++
			newLine++
		case difflib.DiffDelete:
			oldLine++
		case difflib.DiffInsert:
			newLine++
		}
	}

	flushHunk()

	return sb.String()
}

func collectFiles(dir string) (map[string]string, error) {
	files := make(map[string]string)
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if shouldIgnoreEntry(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if shouldIgnoreEntry(info.Name()) {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[rel] = string(data)
		return nil
	})
	if err != nil && os.IsNotExist(err) {
		return files, nil
	}
	return files, err
}
