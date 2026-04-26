package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFrontmatter(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
		wantErr bool
	}{
		{
			name: "standard frontmatter",
			content: `---
name: my-skill
description: A test skill
---
# Content here`,
			want:    "name: my-skill\ndescription: A test skill",
			wantErr: false,
		},
		{
			name:    "no frontmatter",
			content: "Just some content without frontmatter",
			want:    "",
			wantErr: false,
		},
		{
			name: "empty frontmatter",
			content: `---
---
# Content`,
			want:    "",
			wantErr: false,
		},
		{
			name: "frontmatter with multiple fields",
			content: `---
name: test
description: desc
version: "1.0"
---
Body text`,
			want:    "name: test\ndescription: desc\nversion: \"1.0\"",
			wantErr: false,
		},
		{
			name:    "only opening delimiter",
			content: "---\nname: test\nno closing",
			want:    "name: test\nno closing",
			wantErr: false,
		},
		{
			name: "frontmatter with dashes in content",
			content: `---
name: test
---
Some text
---
More text`,
			want:    "name: test",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractFrontmatter(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractFrontmatter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("extractFrontmatter() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseSkillMd(t *testing.T) {
	tmpDir := t.TempDir()

	// Test: valid SKILL.md
	validContent := `---
name: test-skill
description: A test skill
---
# Test Skill Content`
	validPath := filepath.Join(tmpDir, "SKILL.md")
	os.WriteFile(validPath, []byte(validContent), 0o644)

	skill, err := ParseSkillMd(validPath)
	if err != nil {
		t.Fatalf("ParseSkillMd() error = %v", err)
	}
	if skill == nil {
		t.Fatal("ParseSkillMd() returned nil, expected a skill")
	}
	if skill.Name != "test-skill" {
		t.Errorf("Name = %q, want %q", skill.Name, "test-skill")
	}
	if skill.Description != "A test skill" {
		t.Errorf("Description = %q, want %q", skill.Description, "A test skill")
	}

	// Test: SKILL.md without name returns nil
	noNameContent := `---
description: A skill without a name
---
Content`
	noNamePath := filepath.Join(tmpDir, "noname.md")
	os.WriteFile(noNamePath, []byte(noNameContent), 0o644)

	skill2, err := ParseSkillMd(noNamePath)
	if err != nil {
		t.Fatalf("ParseSkillMd() error = %v", err)
	}
	if skill2 != nil {
		t.Error("ParseSkillMd() should return nil for skill without name")
	}

	// Test: nonexistent file
	skill3, err := ParseSkillMd("/nonexistent/SKILL.md")
	if err == nil {
		t.Error("ParseSkillMd() should return error for nonexistent file")
	}
	if skill3 != nil {
		t.Error("ParseSkillMd() should return nil on error")
	}
}

func TestParseSkillMd_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	invalidPath := filepath.Join(tmpDir, "SKILL.md")
	invalidContent := `---
name: bad
description: [broken
---
`
	os.WriteFile(invalidPath, []byte(invalidContent), 0o644)

	parsed, err := ParseSkillMd(invalidPath)
	if err == nil {
		t.Fatal("ParseSkillMd() should return error for invalid YAML")
	}
	if parsed != nil {
		t.Fatal("ParseSkillMd() should return nil skill on parse error")
	}
	if !strings.Contains(err.Error(), "invalid frontmatter YAML") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestDiscoverSkills(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a skill directory structure
	skillDir := filepath.Join(tmpDir, "skills", "my-skill")
	os.MkdirAll(skillDir, 0o755)
	skillContent := `---
name: my-skill
description: Discovered skill
---
Content`
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skillContent), 0o644)

	skills, err := DiscoverSkills(tmpDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error = %v", err)
	}
	if len(skills) == 0 {
		t.Fatal("DiscoverSkills() returned no skills")
	}

	found := false
	for _, s := range skills {
		if s.Name == "my-skill" {
			found = true
			break
		}
	}
	if !found {
		t.Error("DiscoverSkills() did not find my-skill")
	}
}

func TestDiscoverSkills_EmptyDir(t *testing.T) {
	tmpDir := t.TempDir()

	skills, err := DiscoverSkills(tmpDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error = %v", err)
	}
	if len(skills) != 0 {
		t.Errorf("DiscoverSkills() on empty dir returned %d skills, want 0", len(skills))
	}
}

func TestListSkillFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	os.MkdirAll(filepath.Join(tmpDir, "subdir"), 0o755)
	os.WriteFile(filepath.Join(tmpDir, "file1.md"), []byte("content1"), 0o644)
	os.WriteFile(filepath.Join(tmpDir, "subdir", "file2.md"), []byte("content2"), 0o644)

	files, err := ListSkillFiles(tmpDir)
	if err != nil {
		t.Fatalf("ListSkillFiles() error = %v", err)
	}
	if len(files) != 2 {
		t.Errorf("ListSkillFiles() returned %d files, want 2", len(files))
	}
}

func TestCopyDir(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := t.TempDir() + "/dst"

	// Create source structure
	os.MkdirAll(filepath.Join(srcDir, "subdir"), 0o755)
	os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("hello"), 0o644)
	os.WriteFile(filepath.Join(srcDir, "subdir", "file2.txt"), []byte("world"), 0o644)

	err := CopyDir(srcDir, dstDir)
	if err != nil {
		t.Fatalf("CopyDir() error = %v", err)
	}

	// Verify files copied
	data, err := os.ReadFile(filepath.Join(dstDir, "file1.txt"))
	if err != nil {
		t.Fatalf("failed to read copied file: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("file1.txt content = %q, want %q", string(data), "hello")
	}

	data2, err := os.ReadFile(filepath.Join(dstDir, "subdir", "file2.txt"))
	if err != nil {
		t.Fatalf("failed to read copied file: %v", err)
	}
	if string(data2) != "world" {
		t.Errorf("file2.txt content = %q, want %q", string(data2), "world")
	}
}

func TestCompareSkillDirs_Identical(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := t.TempDir()

	// Create identical content
	content := `---
name: test
description: test
---
Content`
	os.WriteFile(filepath.Join(srcDir, "SKILL.md"), []byte(content), 0o644)
	os.WriteFile(filepath.Join(dstDir, "SKILL.md"), []byte(content), 0o644)

	diffs, err := CompareSkillDirs(srcDir, dstDir)
	if err != nil {
		t.Fatalf("CompareSkillDirs() error = %v", err)
	}
	if len(diffs) != 0 {
		t.Errorf("expected no diffs for identical dirs, got %d", len(diffs))
	}
}

func TestCompareSkillDirs_AddedAndDeleted(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := t.TempDir()

	os.WriteFile(filepath.Join(srcDir, "new.txt"), []byte("new file"), 0o644)
	os.WriteFile(filepath.Join(dstDir, "old.txt"), []byte("old file"), 0o644)

	diffs, err := CompareSkillDirs(srcDir, dstDir)
	if err != nil {
		t.Fatalf("CompareSkillDirs() error = %v", err)
	}

	statusMap := make(map[string]string)
	for _, d := range diffs {
		statusMap[d.RelPath] = d.Status
	}

	if statusMap["new.txt"] != "added" {
		t.Errorf("new.txt status = %q, want %q", statusMap["new.txt"], "added")
	}
	if statusMap["old.txt"] != "deleted" {
		t.Errorf("old.txt status = %q, want %q", statusMap["old.txt"], "deleted")
	}
}

func TestCompareSkillDirs_Modified(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := t.TempDir()

	os.WriteFile(filepath.Join(srcDir, "file.txt"), []byte("new content"), 0o644)
	os.WriteFile(filepath.Join(dstDir, "file.txt"), []byte("old content"), 0o644)

	diffs, err := CompareSkillDirs(srcDir, dstDir)
	if err != nil {
		t.Fatalf("CompareSkillDirs() error = %v", err)
	}

	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d", len(diffs))
	}
	if diffs[0].Status != "modified" {
		t.Errorf("diff status = %q, want %q", diffs[0].Status, "modified")
	}
}

func TestHasDifferences(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := t.TempDir()

	// Same content
	os.WriteFile(filepath.Join(srcDir, "file.txt"), []byte("same"), 0o644)
	os.WriteFile(filepath.Join(dstDir, "file.txt"), []byte("same"), 0o644)

	hasDiff, err := HasDifferences(srcDir, dstDir)
	if err != nil {
		t.Fatalf("HasDifferences() error = %v", err)
	}
	if hasDiff {
		t.Error("HasDifferences() = true for identical dirs, want false")
	}

	// Different content
	os.WriteFile(filepath.Join(srcDir, "file.txt"), []byte("changed"), 0o644)

	hasDiff, err = HasDifferences(srcDir, dstDir)
	if err != nil {
		t.Fatalf("HasDifferences() error = %v", err)
	}
	if !hasDiff {
		t.Error("HasDifferences() = false for different dirs, want true")
	}
}

func TestFormatDiff_Empty(t *testing.T) {
	result := FormatDiff(nil)
	if result == "" {
		t.Error("FormatDiff(nil) should return a non-empty string indicating no differences")
	}
}

func TestRemoveSkillDir_RegularDir(t *testing.T) {
	tmpDir := t.TempDir()
	skillDir := filepath.Join(tmpDir, "skill")
	os.MkdirAll(skillDir, 0o755)
	os.WriteFile(filepath.Join(skillDir, "file.txt"), []byte("content"), 0o644)

	err := RemoveSkillDir(skillDir)
	if err != nil {
		t.Fatalf("RemoveSkillDir() error = %v", err)
	}
	if _, err := os.Stat(skillDir); !os.IsNotExist(err) {
		t.Error("directory should be removed after RemoveSkillDir")
	}
}

func TestRemoveSkillDir_Symlink(t *testing.T) {
	tmpDir := t.TempDir()
	targetDir := filepath.Join(tmpDir, "target")
	os.MkdirAll(targetDir, 0o755)

	linkPath := filepath.Join(tmpDir, "link")
	os.Symlink(targetDir, linkPath)

	err := RemoveSkillDir(linkPath)
	if err != nil {
		t.Fatalf("RemoveSkillDir() error = %v", err)
	}
	// Symlink should be removed, but target should still exist
	if _, err := os.Stat(linkPath); !os.IsNotExist(err) {
		t.Error("symlink should be removed after RemoveSkillDir")
	}
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		t.Error("target directory should still exist after RemoveSkillDir on symlink")
	}
}

func TestRemoveSkillDir_Nonexistent(t *testing.T) {
	err := RemoveSkillDir("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Error("RemoveSkillDir() should return error for nonexistent path")
	}
}

func TestSymlinkDir(t *testing.T) {
	tmpDir := t.TempDir()
	srcDir := filepath.Join(tmpDir, "src")
	dstDir := filepath.Join(tmpDir, "dst", "link")

	os.MkdirAll(srcDir, 0o755)

	err := SymlinkDir(srcDir, dstDir)
	if err != nil {
		t.Fatalf("SymlinkDir() error = %v", err)
	}

	// Verify symlink
	target, err := os.Readlink(dstDir)
	if err != nil {
		t.Fatalf("Readlink() error = %v", err)
	}
	if target != srcDir {
		t.Errorf("symlink target = %q, want %q", target, srcDir)
	}
}
