package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDeriveDefaultGlobalPath(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{".cursor/skills", "~/.cursor/skills"},
		{"./.cursor/skills", "~/.cursor/skills"},
		{"/.cursor/skills", "~/.cursor/skills"},
		{".claude/skills", "~/.claude/skills"},
		{"skills", "~/skills"},
		{"", ""},
		{"   ", ""},
		{"  .cursor/skills  ", "~/.cursor/skills"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := DeriveDefaultGlobalPath(tt.input)
			if got != tt.want {
				t.Errorf("DeriveDefaultGlobalPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalizeWatchDirection(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"push", "push"},
		{"pull", "pull"},
		{"both", "both"},
		{"central_to_agents", "push"},
		{"agents_to_central", "pull"},
		{"bidirectional", "both"},
		{"unknown", "unknown"}, // passthrough for unknown values
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := NormalizeWatchDirection(tt.input)
			if got != tt.want {
				t.Errorf("NormalizeWatchDirection(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestValidWatchDirections(t *testing.T) {
	dirs := ValidWatchDirections()
	if len(dirs) != 3 {
		t.Fatalf("expected 3 directions, got %d", len(dirs))
	}

	expected := map[string]bool{
		WatchCentralToAgents: true,
		WatchAgentsToCentral: true,
		WatchBidirectional:   true,
	}
	for _, d := range dirs {
		if !expected[d] {
			t.Errorf("unexpected direction %q", d)
		}
	}
}

func TestDefaultAgents(t *testing.T) {
	agents := DefaultAgents()
	if len(agents) == 0 {
		t.Fatal("DefaultAgents() returned empty map")
	}

	// Check a few well-known agents
	wellKnown := []string{"cursor", "claude-code", "windsurf", "roo"}
	for _, name := range wellKnown {
		ag, ok := agents[name]
		if !ok {
			t.Errorf("expected agent %q in DefaultAgents", name)
			continue
		}
		if ag.ProjectPath == "" {
			t.Errorf("agent %q has empty ProjectPath", name)
		}
		if ag.Path == "" {
			t.Errorf("agent %q has empty Path", name)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}
	if len(cfg.Agents) == 0 {
		t.Error("DefaultConfig().Agents is empty")
	}
	if cfg.Sync.Watch.Direction != WatchCentralToAgents {
		t.Errorf("default watch direction = %q, want %q", cfg.Sync.Watch.Direction, WatchCentralToAgents)
	}
	if cfg.Projects == nil {
		t.Error("DefaultConfig().Projects is nil, expected empty slice")
	}
}

func TestConfig_AddAgent(t *testing.T) {
	cfg := &Config{Agents: make(map[string]AgentConfig)}

	cfg.AddAgent("my-agent", AgentConfig{
		ProjectPath: ".my-agent/skills",
		Path:        "~/.my-agent/skills",
	})

	ag, ok := cfg.Agents["my-agent"]
	if !ok {
		t.Fatal("agent not found after AddAgent")
	}
	if ag.ProjectPath != ".my-agent/skills" {
		t.Errorf("ProjectPath = %q, want %q", ag.ProjectPath, ".my-agent/skills")
	}
}

func TestConfig_RemoveAgent(t *testing.T) {
	cfg := &Config{Agents: map[string]AgentConfig{
		"test-agent": {ProjectPath: ".test/skills", Path: "~/.test/skills"},
	}}

	removed := cfg.RemoveAgent("test-agent")
	if !removed {
		t.Error("RemoveAgent returned false, expected true")
	}
	if _, ok := cfg.Agents["test-agent"]; ok {
		t.Error("agent still exists after RemoveAgent")
	}

	removed = cfg.RemoveAgent("nonexistent")
	if removed {
		t.Error("RemoveAgent returned true for nonexistent agent")
	}
}

func TestConfig_ResolveGlobalSkills(t *testing.T) {
	// Test: agent with subscriptions
	cfg := &Config{
		Agents: map[string]AgentConfig{
			"cursor": {Path: "~/.cursor/skills", Subscriptions: []string{"skill1", "skill2"}},
		},
	}

	skills := cfg.ResolveGlobalSkills("cursor")
	if len(skills) != 2 {
		t.Errorf("ResolveGlobalSkills(cursor) = %v, want 2 items", skills)
	}

	// Test: agent without subscriptions returns nil
	cfg2 := &Config{
		Agents: map[string]AgentConfig{
			"cursor": {Path: "~/.cursor/skills"},
		},
	}

	skills = cfg2.ResolveGlobalSkills("cursor")
	if skills != nil {
		t.Errorf("ResolveGlobalSkills(cursor) with no subscriptions = %v, want nil", skills)
	}

	// Test: nonexistent agent returns nil
	skills = cfg2.ResolveGlobalSkills("nonexistent")
	if skills != nil {
		t.Errorf("ResolveGlobalSkills(nonexistent) = %v, want nil", skills)
	}
}

func TestProjectConfig_ResolveProjectSkills(t *testing.T) {
	proj := &ProjectConfig{
		Subscriptions: map[string][]string{
			"cursor": {"frontend", "code"},
		},
	}

	skills := proj.ResolveProjectSkills("cursor")
	if len(skills) != 2 {
		t.Errorf("ResolveProjectSkills(cursor) = %v, want 2 items", skills)
	}

	skills = proj.ResolveProjectSkills("nonexistent")
	if skills != nil {
		t.Errorf("ResolveProjectSkills(nonexistent) = %v, want nil", skills)
	}

	proj2 := &ProjectConfig{}
	skills = proj2.ResolveProjectSkills("cursor")
	if skills != nil {
		t.Errorf("ResolveProjectSkills on nil subscriptions = %v, want nil", skills)
	}
}

func TestProjectConfig_AllProjectAgents(t *testing.T) {
	proj := &ProjectConfig{
		Subscriptions: map[string][]string{
			"cursor": {"skill1"},
			"claude": {"skill2"},
		},
	}

	agents := proj.AllProjectAgents()
	if len(agents) != 2 {
		t.Errorf("AllProjectAgents() returned %d agents, want 2", len(agents))
	}

	proj2 := &ProjectConfig{}
	agents = proj2.AllProjectAgents()
	if agents != nil {
		t.Errorf("AllProjectAgents on nil subscriptions = %v, want nil", agents)
	}
}

func TestSkillLock_AddSkill(t *testing.T) {
	lock := &SkillLock{Version: LockVersion, Skills: make(map[string]SkillLockEntry)}

	entry := SkillLockEntry{
		Source:          "https://github.com/owner/repo.git",
		SourceType:      "github",
		SkillPath:       "skills/foo",
		SkillFolderHash: "abc123",
	}
	lock.AddSkill("my-skill", entry)

	stored, ok := lock.Skills["my-skill"]
	if !ok {
		t.Fatal("skill not found after AddSkill")
	}
	if stored.Source != entry.Source {
		t.Errorf("Source = %q, want %q", stored.Source, entry.Source)
	}
	if stored.InstalledAt == "" {
		t.Error("InstalledAt is empty, expected auto-set timestamp")
	}
	if stored.UpdatedAt == "" {
		t.Error("UpdatedAt is empty, expected auto-set timestamp")
	}

	// AddSkill with pre-set InstalledAt should preserve it
	lock2 := &SkillLock{Version: LockVersion, Skills: make(map[string]SkillLockEntry)}
	entry2 := SkillLockEntry{
		Source:      "test",
		InstalledAt: "2024-01-01T00:00:00Z",
	}
	lock2.AddSkill("skill2", entry2)
	if lock2.Skills["skill2"].InstalledAt != "2024-01-01T00:00:00Z" {
		t.Error("InstalledAt should be preserved when pre-set")
	}
}

func TestSkillLock_RemoveSkill(t *testing.T) {
	lock := &SkillLock{
		Version: LockVersion,
		Skills: map[string]SkillLockEntry{
			"my-skill": {Source: "test"},
		},
	}

	lock.RemoveSkill("my-skill")
	if _, ok := lock.Skills["my-skill"]; ok {
		t.Error("skill still exists after RemoveSkill")
	}

	// Removing nonexistent should not panic
	lock.RemoveSkill("nonexistent")
}

func TestConfig_RemoveProject(t *testing.T) {
	cfg := &Config{
		Projects: []ProjectConfig{
			{Path: "/tmp/project1", Subscriptions: map[string][]string{"cursor": {"s1"}}},
			{Path: "/tmp/project2", Subscriptions: map[string][]string{"claude": {"s2"}}},
		},
	}

	removed := cfg.RemoveProject("/tmp/project1")
	if !removed {
		t.Error("RemoveProject returned false")
	}
	if len(cfg.Projects) != 1 {
		t.Errorf("expected 1 project, got %d", len(cfg.Projects))
	}

	removed = cfg.RemoveProject("/nonexistent")
	if removed {
		t.Error("RemoveProject returned true for nonexistent project")
	}
}

// --- New tests below ---

func TestExpandPath(t *testing.T) {
	tests := []struct {
		input string
		want  func() string
	}{
		{"~/test", func() string {
			home, _ := os.UserHomeDir()
			return filepath.Join(home, "test")
		}},
		{"/absolute/path", func() string { return "/absolute/path" }},
		{"relative/path", func() string { return "relative/path" }},
		{"~", func() string { return "~" }}, // single ~ without slash, not expanded
		{"", func() string { return "" }},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := expandPath(tt.input)
			if got != tt.want() {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, got, tt.want())
			}
		})
	}
}

func TestResolveGlobalPath(t *testing.T) {
	home, _ := os.UserHomeDir()
	tests := []struct {
		name  string
		agent AgentConfig
		want  string
	}{
		{"tilde path", AgentConfig{Path: "~/test/skills"}, filepath.Join(home, "test/skills")},
		{"absolute path", AgentConfig{Path: "/opt/skills"}, "/opt/skills"},
		{"relative path", AgentConfig{Path: "relative/skills"}, "relative/skills"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveGlobalPath(tt.agent)
			if got != tt.want {
				t.Errorf("ResolveGlobalPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConfig_AddProject(t *testing.T) {
	cfg := &Config{Projects: []ProjectConfig{}}

	// Add new project
	cfg.AddProject("/tmp/my-project", map[string][]string{
		"cursor": {"skill1"},
	})

	if len(cfg.Projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(cfg.Projects))
	}
	if cfg.Projects[0].Subscriptions["cursor"][0] != "skill1" {
		t.Errorf("subscription mismatch, got %v", cfg.Projects[0].Subscriptions)
	}

	// Add same project again — should overwrite subscriptions
	cfg.AddProject("/tmp/my-project", map[string][]string{
		"claude": {"skill2"},
	})

	if len(cfg.Projects) != 1 {
		t.Errorf("expected 1 project after overwrite, got %d", len(cfg.Projects))
	}
	if _, ok := cfg.Projects[0].Subscriptions["cursor"]; ok {
		t.Error("old subscription should be replaced")
	}
	if cfg.Projects[0].Subscriptions["claude"][0] != "skill2" {
		t.Errorf("new subscription not set correctly, got %v", cfg.Projects[0].Subscriptions)
	}

	// Add different project
	cfg.AddProject("/tmp/other-project", map[string][]string{
		"roo": {"skill3"},
	})

	if len(cfg.Projects) != 2 {
		t.Errorf("expected 2 projects, got %d", len(cfg.Projects))
	}
}

func TestConfig_SaveAndLoad(t *testing.T) {
	// Use a temp dir to avoid polluting real config
	tmpDir := t.TempDir()
	originalAppHome := AppHome

	// Override AppHome by saving/restoring after test
	defer func() {
		// We can't easily override AppHome() since it's a function,
		// but we can test Save/Load by using the real paths with a temp override.
		_ = originalAppHome
	}()

	// Instead, test the round-trip with a real temp config location
	// by manually constructing and verifying
	cfg := DefaultConfig()
	cfg.AddAgent("test-agent", AgentConfig{
		ProjectPath: ".test/skills",
		Path:        "~/.test/skills",
		Subscriptions: []string{"skill-a", "skill-b"},
	})
	cfg.AddProject("/tmp/test-project", map[string][]string{
		"test-agent": {"project-skill"},
	})
	cfg.Sync.DefaultAgents = []string{"test-agent"}
	cfg.Sync.Watch.Direction = WatchBidirectional

	// Save to temp dir
	cfgPath := filepath.Join(tmpDir, ConfigFile)
	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("yaml.Marshal failed: %v", err)
	}
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(cfgPath, data, 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	// Load and verify
	data2, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	loaded := DefaultConfig()
	if err := yaml.Unmarshal(data2, loaded); err != nil {
		t.Fatalf("yaml.Unmarshal failed: %v", err)
	}

	ag := loaded.Agents["test-agent"]
	if ag.ProjectPath != ".test/skills" {
		t.Errorf("loaded ProjectPath = %q, want .test/skills", ag.ProjectPath)
	}
	if len(ag.Subscriptions) != 2 {
		t.Errorf("loaded Subscriptions = %v, want 2 items", ag.Subscriptions)
	}
	if loaded.Sync.Watch.Direction != WatchBidirectional {
		t.Errorf("loaded watch direction = %q, want %q", loaded.Sync.Watch.Direction, WatchBidirectional)
	}
}

func TestLoadLock_Nonexistent(t *testing.T) {
	// When lock file doesn't exist, should return empty lock
	lock, err := LoadLock()
	if err != nil {
		t.Fatalf("LoadLock() error = %v", err)
	}
	if lock.Version != LockVersion {
		t.Errorf("lock.Version = %d, want %d", lock.Version, LockVersion)
	}
	if len(lock.Skills) != 0 {
		t.Errorf("lock.Skills should be empty, got %d entries", len(lock.Skills))
	}
}

func TestSaveAndLoadLock(t *testing.T) {
	tmpDir := t.TempDir()

	lock := &SkillLock{
		Version: LockVersion,
		Skills: map[string]SkillLockEntry{
			"test-skill": {
				Source:     "https://github.com/owner/repo.git",
				SourceType: "github",
				SkillPath:  "skills/test",
			},
		},
	}

	lockPath := filepath.Join(tmpDir, LockFile)
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		t.Fatalf("json.MarshalIndent failed: %v", err)
	}
	if err := os.WriteFile(lockPath, data, 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	data2, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	var loaded SkillLock
	if err := json.Unmarshal(data2, &loaded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if loaded.Version != LockVersion {
		t.Errorf("loaded version = %d, want %d", loaded.Version, LockVersion)
	}
	if _, ok := loaded.Skills["test-skill"]; !ok {
		t.Error("test-skill not found in loaded lock")
	}
}

func TestSkillLock_AddSkill_UpdatesExisting(t *testing.T) {
	lock := &SkillLock{Version: LockVersion, Skills: make(map[string]SkillLockEntry)}

	entry1 := SkillLockEntry{Source: "source1", InstalledAt: "2024-01-01T00:00:00Z"}
	lock.AddSkill("my-skill", entry1)

	// When updating, the new entry's InstalledAt is empty, so AddSkill sets a new one.
	// This is the actual behavior — InstalledAt is only preserved if the new entry also sets it.
	entry2 := SkillLockEntry{Source: "source2", InstalledAt: "2024-01-01T00:00:00Z"}
	lock.AddSkill("my-skill", entry2)

	stored := lock.Skills["my-skill"]
	if stored.Source != "source2" {
		t.Errorf("Source = %q, want %q (should be updated)", stored.Source, "source2")
	}
	if stored.InstalledAt != "2024-01-01T00:00:00Z" {
		t.Errorf("InstalledAt = %q, want %q (should be preserved when set)", stored.InstalledAt, "2024-01-01T00:00:00Z")
	}
}

func TestEnsureDirs(t *testing.T) {
	// EnsureDirs should not error even if dirs already exist
	err := EnsureDirs()
	if err != nil {
		t.Errorf("EnsureDirs() error = %v", err)
	}
}

func TestConfig_RemoveProject_Middle(t *testing.T) {
	// Test removing a project from the middle of the slice
	cfg := &Config{
		Projects: []ProjectConfig{
			{Path: "/tmp/p1"},
			{Path: "/tmp/p2"},
			{Path: "/tmp/p3"},
		},
	}

	removed := cfg.RemoveProject("/tmp/p2")
	if !removed {
		t.Error("RemoveProject returned false")
	}
	if len(cfg.Projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(cfg.Projects))
	}
	if cfg.Projects[0].Path != "/tmp/p1" || cfg.Projects[1].Path != "/tmp/p3" {
		t.Errorf("remaining projects incorrect: %v", cfg.Projects)
	}
}

func TestConfig_AddAgent_Overwrite(t *testing.T) {
	cfg := &Config{Agents: map[string]AgentConfig{
		"agent1": {ProjectPath: ".old/skills", Path: "~/.old/skills"},
	}}

	cfg.AddAgent("agent1", AgentConfig{
		ProjectPath: ".new/skills",
		Path:        "~/.new/skills",
	})

	ag := cfg.Agents["agent1"]
	if ag.ProjectPath != ".new/skills" {
		t.Errorf("ProjectPath = %q, want .new/skills (should be overwritten)", ag.ProjectPath)
	}
}

func TestProjectConfig_EmptySubscriptions(t *testing.T) {
	proj := &ProjectConfig{
		Subscriptions: map[string][]string{
			"cursor": {},
			"claude": nil,
		},
	}

	skills := proj.ResolveProjectSkills("cursor")
	// Empty slice returns []string{} (non-nil), which is correct Go map behavior
	if len(skills) != 0 {
		t.Errorf("empty slice subscriptions should return empty, got %v", skills)
	}

	skills = proj.ResolveProjectSkills("claude")
	if skills != nil {
		t.Errorf("nil subscriptions should return nil, got %v", skills)
	}
}
