package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rouguangruye/skill-sync/internal/config"
)

func TestShortenPath(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"home path", filepath.Join(home, "projects/my-app"), "~/projects/my-app"},
		{"non-home path", "/opt/projects/my-app", "/opt/projects/my-app"},
		{"exact home", home, "~"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShortenPath(tt.input)
			if got != tt.want {
				t.Errorf("ShortenPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestResolveProjectSkillsDir(t *testing.T) {
	agents := map[string]config.AgentConfig{
		"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
	}

	tests := []struct {
		name       string
		project    string
		agentName  string
		wantSuffix string
	}{
		{"known agent", "/tmp/project", "cursor", ".cursor/skills"},
		{"unknown agent", "/tmp/project", "unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveProjectSkillsDir(tt.project, tt.agentName, agents)
			if tt.wantSuffix == "" {
				if got != "" {
					t.Errorf("ResolveProjectSkillsDir() = %q, want empty", got)
				}
			} else {
				if !filepath.IsAbs(got) {
					t.Errorf("ResolveProjectSkillsDir() = %q, expected absolute path", got)
				}
				if got != filepath.Join(tt.project, tt.wantSuffix) {
					t.Errorf("ResolveProjectSkillsDir() = %q, want path ending with %q", got, tt.wantSuffix)
				}
			}
		})
	}
}

func TestScanSkillsInDir(t *testing.T) {
	tmpDir := t.TempDir()

	// Create skill directories with SKILL.md
	skillDir := filepath.Join(tmpDir, "my-skill")
	os.MkdirAll(skillDir, 0o755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: test\n---"), 0o644)

	// Create a directory without SKILL.md (should be ignored)
	noSkillDir := filepath.Join(tmpDir, "no-skill")
	os.MkdirAll(noSkillDir, 0o755)

	// Create a file (not a directory, should be ignored)
	os.WriteFile(filepath.Join(tmpDir, "readme.md"), []byte("not a skill dir"), 0o644)

	skills, err := ScanSkillsInDir(tmpDir)
	if err != nil {
		t.Fatalf("ScanSkillsInDir() error = %v", err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill, got %d", len(skills))
	}
	if skills[0] != "my-skill" {
		t.Errorf("skill name = %q, want %q", skills[0], "my-skill")
	}
}

func TestScanSkillsInDir_Nonexistent(t *testing.T) {
	skills, err := ScanSkillsInDir("/nonexistent/path")
	if err != nil {
		t.Fatalf("ScanSkillsInDir() error = %v", err)
	}
	if len(skills) != 0 {
		t.Errorf("expected 0 skills for nonexistent dir, got %d", len(skills))
	}
}

func TestScanSkillsInDir_Empty(t *testing.T) {
	tmpDir := t.TempDir()

	skills, err := ScanSkillsInDir(tmpDir)
	if err != nil {
		t.Fatalf("ScanSkillsInDir() error = %v", err)
	}
	if len(skills) != 0 {
		t.Errorf("expected 0 skills for empty dir, got %d", len(skills))
	}
}

func TestDetectInstalledAgents(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
		},
	}

	// This test depends on the actual filesystem state,
	// so we just verify it doesn't error and returns a list
	agents := DetectInstalledAgents(cfg)
	// The result depends on whether ~/.cursor/ exists on the test system
	_ = agents
}

func TestDetectProjectAgents(t *testing.T) {
	tmpDir := t.TempDir()

	// Create an agent directory structure in the project
	cursorDir := filepath.Join(tmpDir, ".cursor")
	os.MkdirAll(cursorDir, 0o755)

	agents := map[string]config.AgentConfig{
		"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
		"claude": {ProjectPath: ".claude/skills", Path: "~/.claude/skills"},
	}

	detected := DetectProjectAgents(tmpDir, agents)
	found := false
	for _, name := range detected {
		if name == "cursor" {
			found = true
			break
		}
	}
	if !found {
		t.Error("cursor should be detected as installed in project")
	}

	// claude should NOT be detected since .claude dir doesn't exist
	for _, name := range detected {
		if name == "claude" {
			t.Error("claude should not be detected (directory doesn't exist)")
		}
	}
}

func TestListCentralSkills_Nonexistent(t *testing.T) {
	// SkillsHome() may or may not exist, so we just test it doesn't panic
	skills, err := ListCentralSkills()
	if err != nil {
		t.Logf("ListCentralSkills() error = %v (may be expected)", err)
	}
	_ = skills
}

func TestDirExists(t *testing.T) {
	tmpDir := t.TempDir()

	if !dirExists(tmpDir) {
		t.Errorf("dirExists(%q) = false, want true", tmpDir)
	}

	if dirExists("/nonexistent") {
		t.Error("dirExists should return false for nonexistent dir")
	}
}

func TestFileExists(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(filePath, []byte("test"), 0o644)

	if !fileExists(filePath) {
		t.Errorf("fileExists(%q) = false, want true", filePath)
	}

	if fileExists(tmpDir) {
		t.Error("fileExists should return false for directory")
	}

	if fileExists("/nonexistent/file.txt") {
		t.Error("fileExists should return false for nonexistent file")
	}
}
