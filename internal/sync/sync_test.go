package sync

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/rouguangruye/skill-sync/internal/config"
)

func TestResolveAgentName(t *testing.T) {
	agents := map[string]config.AgentConfig{
		"cursor":      {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
		"claude-code": {ProjectPath: ".claude/skills", Path: "~/.claude/skills"},
		"copilot":     {ProjectPath: ".copilot/skills", Path: "~/.copilot/skills"},
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"exact match cursor", "cursor", "cursor"},
		{"exact match claude-code", "claude-code", "claude-code"},
		{"prefix match claude", "claude", "claude-code"},
		{"unknown agent", "nonexistent", ""},
		// Empty string matches via HasPrefix(key, "") which is always true,
		// so it returns empty string (ambiguous: all agents match).
		{"empty string is ambiguous", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveAgentName(tt.input, agents)
			if got != tt.want {
				t.Errorf("resolveAgentName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestResolveAgentName_AmbiguousPrefix(t *testing.T) {
	// When multiple agents share a prefix, resolveAgentName should return ""
	// because the match is ambiguous.
	agents := map[string]config.AgentConfig{
		"claude-code": {ProjectPath: ".claude/skills", Path: "~/.claude/skills"},
		"claude-mini": {ProjectPath: ".claude-mini/skills", Path: "~/.claude-mini/skills"},
	}

	got := resolveAgentName("claude", agents)
	if got != "" {
		t.Errorf("resolveAgentName(%q) = %q, want empty string (ambiguous)", "claude", got)
	}

	// Exact match should still work
	got = resolveAgentName("claude-code", agents)
	if got != "claude-code" {
		t.Errorf("resolveAgentName(%q) = %q, want %q", "claude-code", got, "claude-code")
	}
}

func TestResolveAgentName_EmptyAgents(t *testing.T) {
	agents := map[string]config.AgentConfig{}

	got := resolveAgentName("anything", agents)
	if got != "" {
		t.Errorf("resolveAgentName on empty agents = %q, want empty string", got)
	}
}

func TestFilterSkills(t *testing.T) {
	allSkills := []string{"frontend", "backend", "database", "devops"}

	tests := []struct {
		name         string
		allSkills    []string
		subscription []string
		cliFilter    []string
		want         []string
	}{
		{
			name:         "no filter no subscription returns nil",
			allSkills:    allSkills,
			subscription: nil,
			cliFilter:    nil,
			want:         nil,
		},
		{
			name:         "subscription filters skills",
			allSkills:    allSkills,
			subscription: []string{"frontend", "database"},
			cliFilter:    nil,
			want:         []string{"frontend", "database"},
		},
		{
			name:         "cliFilter overrides subscription",
			allSkills:    allSkills,
			subscription: []string{"frontend", "database"},
			cliFilter:    []string{"backend"},
			want:         []string{"backend"},
		},
		{
			name:         "cliFilter with nonexistent skill returns empty",
			allSkills:    allSkills,
			subscription: nil,
			cliFilter:    []string{"nonexistent"},
			want:         nil,
		},
		{
			name:         "subscription with nonexistent skill returns only matches",
			allSkills:    allSkills,
			subscription: []string{"frontend", "nonexistent"},
			cliFilter:    nil,
			want:         []string{"frontend"},
		},
		{
			name:         "empty allSkills returns nil",
			allSkills:    nil,
			subscription: []string{"frontend"},
			cliFilter:    nil,
			want:         nil,
		},
		{
			name:         "cliFilter takes priority over subscription",
			allSkills:    allSkills,
			subscription: []string{"frontend", "backend"},
			cliFilter:    []string{"devops"},
			want:         []string{"devops"},
		},
		{
			name:         "both subscription and cliFilter empty returns nil",
			allSkills:    allSkills,
			subscription: []string{},
			cliFilter:    []string{},
			want:         nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterSkills(tt.allSkills, tt.subscription, tt.cliFilter)

			// Sort both for consistent comparison
			sort.Strings(got)
			sort.Strings(tt.want)

			if len(got) != len(tt.want) {
				t.Errorf("filterSkills() = %v, want %v", got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("filterSkills()[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestResolveTargets_DefaultAgents(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills", Subscriptions: []string{"skill1"}},
			"claude": {ProjectPath: ".claude/skills", Path: "~/.claude/skills"},
		},
		Sync: config.SyncConfig{
			DefaultAgents: []string{"cursor"},
		},
	}

	targets := ResolveTargets(cfg, nil, nil, false, true)
	if len(targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(targets))
	}
	if targets[0].AgentName != "cursor" {
		t.Errorf("target agent = %q, want %q", targets[0].AgentName, "cursor")
	}
	if targets[0].Scope != "global" {
		t.Errorf("target scope = %q, want %q", targets[0].Scope, "global")
	}
}

func TestResolveTargets_SpecificAgent(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
		},
	}

	targets := ResolveTargets(cfg, []string{"cursor"}, nil, false, false)
	if len(targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(targets))
	}
	if targets[0].AgentName != "cursor" {
		t.Errorf("target agent = %q, want %q", targets[0].AgentName, "cursor")
	}
}

func TestResolveTargets_UnknownAgent(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
		},
	}

	targets := ResolveTargets(cfg, []string{"nonexistent"}, nil, false, false)
	if len(targets) != 0 {
		t.Errorf("expected 0 targets for unknown agent, got %d", len(targets))
	}
}

func TestResolveTargets_PrefixAgent(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"claude-code": {ProjectPath: ".claude/skills", Path: "~/.claude/skills"},
		},
	}

	targets := ResolveTargets(cfg, []string{"claude"}, nil, false, false)
	if len(targets) != 1 {
		t.Fatalf("expected 1 target for prefix match, got %d", len(targets))
	}
	if targets[0].AgentName != "claude-code" {
		t.Errorf("target agent = %q, want %q", targets[0].AgentName, "claude-code")
	}
}

func TestResolveTargets_NoDefaultAgents(t *testing.T) {
	cfg := &config.Config{
		Agents: map[string]config.AgentConfig{
			"cursor": {ProjectPath: ".cursor/skills", Path: "~/.cursor/skills"},
		},
		Sync: config.SyncConfig{
			DefaultAgents: []string{},
		},
	}

	targets := ResolveTargets(cfg, nil, nil, false, true)
	if len(targets) != 0 {
		t.Errorf("expected 0 targets with no defaults, got %d", len(targets))
	}
}

func TestDirExists(t *testing.T) {
	tmpDir := t.TempDir()

	if !dirExists(tmpDir) {
		t.Errorf("dirExists(%q) = false, want true", tmpDir)
	}

	if dirExists("/nonexistent/dir/that/does/not/exist") {
		t.Error("dirExists should return false for nonexistent dir")
	}

	// Create a file, dirExists should return false for a file
	tmpFile, err := os.CreateTemp(tmpDir, "testfile")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()
	if dirExists(tmpFile.Name()) {
		t.Error("dirExists should return false for a file")
	}
}

func TestPushDiffOnlyDoesNotCreateProjectDir(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	centralSkillDir := filepath.Join(config.SkillsHome(), "demo")
	if err := os.MkdirAll(centralSkillDir, 0o755); err != nil {
		t.Fatalf("failed to create central skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(centralSkillDir, "SKILL.md"), []byte("---\nname: demo\ndescription: test\n---\n"), 0o644); err != nil {
		t.Fatalf("failed to write SKILL.md: %v", err)
	}

	projectSkillsDir := filepath.Join(t.TempDir(), ".cursor", "skills")
	targets := []SyncTarget{
		{
			AgentName: "cursor",
			Dir:       projectSkillsDir,
			Scope:     "project",
			Project:   filepath.Dir(filepath.Dir(projectSkillsDir)),
			Skills:    []string{"demo"},
		},
	}

	if err := Push(targets, SyncOptions{DiffOnly: true}); err != nil {
		t.Fatalf("Push diff-only failed: %v", err)
	}
	if dirExists(projectSkillsDir) {
		t.Fatalf("diff-only push should not create target directory: %s", projectSkillsDir)
	}
}
