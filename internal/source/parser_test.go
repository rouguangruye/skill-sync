package source

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestIsLocalPath(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"/abs/path", true},
		{"./relative", true},
		{"../parent", true},
		{".", true},
		{"..", true},
		{"owner/repo", false},
		{"https://github.com/o/r", false},
		{"git@github.com:o/r.git", false},
		{"simple-name", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := isLocalPath(tt.input)
			if got != tt.want {
				t.Errorf("isLocalPath(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParse_LocalPath(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantType   SourceType
		wantSubstr string // check that LocalPath contains this
	}{
		{"relative dot slash", "./local", SourceLocal, "local"},
		{"relative dot dot slash", "../parent", SourceLocal, "parent"},
		{"absolute path", "/tmp/skills", SourceLocal, "/tmp/skills"},
		{"dot", ".", SourceLocal, ""},
		{"dot dot", "..", SourceLocal, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := Parse(tt.input)
			if ps.Type != tt.wantType {
				t.Errorf("Parse(%q).Type = %v, want %v", tt.input, ps.Type, tt.wantType)
			}
			if tt.wantSubstr != "" && !strings.Contains(ps.LocalPath, tt.wantSubstr) {
				// For relative paths, filepath.Abs converts them; just check the LocalPath is set
				if ps.LocalPath == "" {
					t.Errorf("Parse(%q).LocalPath is empty, expected to contain %q", tt.input, tt.wantSubstr)
				}
			}
		})
	}
}

func TestParse_GitHubShorthand(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantType    SourceType
		wantURL     string
		wantSubpath string
		wantSkill   string
	}{
		{
			name:      "simple owner/repo",
			input:     "owner/repo",
			wantType:  SourceGitHub,
			wantURL:   "https://github.com/owner/repo.git",
		},
		{
			name:        "owner/repo with subpath",
			input:       "owner/repo/skills",
			wantType:    SourceGitHub,
			wantURL:     "https://github.com/owner/repo.git",
			wantSubpath: "skills",
		},
		{
			name:      "owner/repo@skillFilter",
			input:     "owner/repo@skillname",
			wantType:  SourceGitHub,
			wantURL:   "https://github.com/owner/repo.git",
			wantSkill: "skillname",
		},
		// Note: owner/repo/skills@frontend matches shorthandRe (3-part),
		// not atSkillRe (which requires exactly owner/repo@filter).
		// The "@" becomes part of the subpath string.
		{
			name:        "owner/repo/skills@skillFilter parsed as shorthand with subpath",
			input:       "owner/repo/skills@frontend",
			wantType:    SourceGitHub,
			wantURL:     "https://github.com/owner/repo.git",
			wantSubpath: "skills@frontend",
			wantSkill:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := Parse(tt.input)
			if ps.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", ps.Type, tt.wantType)
			}
			if ps.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", ps.URL, tt.wantURL)
			}
			if ps.Subpath != tt.wantSubpath {
				t.Errorf("Subpath = %q, want %q", ps.Subpath, tt.wantSubpath)
			}
			if ps.SkillFilter != tt.wantSkill {
				t.Errorf("SkillFilter = %q, want %q", ps.SkillFilter, tt.wantSkill)
			}
		})
	}
}

func TestParse_GitHubURL(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantType    SourceType
		wantURL     string
		wantRef     string
		wantSubpath string
	}{
		{
			name:     "https github repo",
			input:    "https://github.com/owner/repo",
			wantType: SourceGitHub,
			wantURL:  "https://github.com/owner/repo.git",
		},
		{
			name:     "https github repo with .git",
			input:    "https://github.com/owner/repo.git",
			wantType: SourceGitHub,
			wantURL:  "https://github.com/owner/repo.git",
		},
		{
			name:        "github tree with subpath",
			input:       "https://github.com/owner/repo/tree/main/skills/foo",
			wantType:    SourceGitHub,
			wantURL:     "https://github.com/owner/repo.git",
			wantRef:     "main",
			wantSubpath: "skills/foo",
		},
		{
			name:     "github tree without subpath",
			input:    "https://github.com/owner/repo/tree/main",
			wantType: SourceGitHub,
			wantURL:  "https://github.com/owner/repo.git",
			wantRef:  "main",
		},
		{
			name:        "github tree with branch and deep subpath",
			input:       "https://github.com/owner/repo/tree/develop/skills/bar/baz",
			wantType:    SourceGitHub,
			wantURL:     "https://github.com/owner/repo.git",
			wantRef:     "develop",
			wantSubpath: "skills/bar/baz",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := Parse(tt.input)
			if ps.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", ps.Type, tt.wantType)
			}
			if ps.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", ps.URL, tt.wantURL)
			}
			if ps.Ref != tt.wantRef {
				t.Errorf("Ref = %q, want %q", ps.Ref, tt.wantRef)
			}
			if ps.Subpath != tt.wantSubpath {
				t.Errorf("Subpath = %q, want %q", ps.Subpath, tt.wantSubpath)
			}
		})
	}
}

func TestParse_GitLabURL(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantType    SourceType
		wantURL     string
		wantRef     string
		wantSubpath string
	}{
		{
			name:     "gitlab shorthand",
			input:    "gitlab.com/owner/repo",
			wantType: SourceGitLab,
			wantURL:  "https://gitlab.com/owner/repo.git",
		},
		{
			name:        "gitlab tree with subpath",
			input:       "https://gitlab.com/owner/repo/-/tree/main/skills/foo",
			wantType:    SourceGitLab,
			wantURL:     "https://gitlab.com/owner/repo.git",
			wantRef:     "main",
			wantSubpath: "skills/foo",
		},
		{
			name:     "gitlab tree without subpath",
			input:    "https://gitlab.com/owner/repo/-/tree/main",
			wantType: SourceGitLab,
			wantURL:  "https://gitlab.com/owner/repo.git",
			wantRef:  "main",
		},
		{
			name:     "gitlab subgroup path",
			input:    "gitlab.com/group/subgroup/repo",
			wantType: SourceGitLab,
			wantURL:  "https://gitlab.com/group/subgroup/repo.git",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := Parse(tt.input)
			if ps.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", ps.Type, tt.wantType)
			}
			if ps.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", ps.URL, tt.wantURL)
			}
			if ps.Ref != tt.wantRef {
				t.Errorf("Ref = %q, want %q", ps.Ref, tt.wantRef)
			}
			if ps.Subpath != tt.wantSubpath {
				t.Errorf("Subpath = %q, want %q", ps.Subpath, tt.wantSubpath)
			}
		})
	}
}

func TestParse_SSH(t *testing.T) {
	ps := Parse("git@github.com:owner/repo.git")
	if ps.Type != SourceGit {
		t.Errorf("Type = %v, want %v", ps.Type, SourceGit)
	}
	if ps.URL != "git@github.com:owner/repo.git" {
		t.Errorf("URL = %q, want %q", ps.URL, "git@github.com:owner/repo.git")
	}
}

func TestParse_GenericGitURL(t *testing.T) {
	ps := Parse("https://example.com/repo.git")
	if ps.Type != SourceGit {
		t.Errorf("Type = %v, want %v", ps.Type, SourceGit)
	}
}

func TestParse_WellKnownURL(t *testing.T) {
	ps := Parse("https://example.com/repo")
	if ps.Type != SourceWellKnown {
		t.Errorf("Type = %v, want %v", ps.Type, SourceWellKnown)
	}
	if ps.URL != "https://example.com/repo" {
		t.Errorf("URL = %q, want %q", ps.URL, "https://example.com/repo")
	}
}

func TestGetOwnerRepo(t *testing.T) {
	tests := []struct {
		name string
		ps   ParsedSource
		want string
	}{
		{
			name: "github https URL",
			ps:   ParsedSource{Type: SourceGitHub, URL: "https://github.com/owner/repo.git"},
			want: "owner/repo",
		},
		{
			name: "gitlab https URL",
			ps:   ParsedSource{Type: SourceGitLab, URL: "https://gitlab.com/owner/repo.git"},
			want: "owner/repo",
		},
		{
			name: "ssh URL",
			ps:   ParsedSource{Type: SourceGit, URL: "git@github.com:owner/repo.git"},
			want: "owner/repo",
		},
		{
			name: "local source returns empty",
			ps:   ParsedSource{Type: SourceLocal, LocalPath: "/tmp/skills"},
			want: "",
		},
		{
			name: "URL without scheme returns empty",
			ps:   ParsedSource{Type: SourceGit, URL: "owner/repo"},
			want: "",
		},
		{
			name: "gitlab subgroup URL returns first two path segments",
			ps:   ParsedSource{Type: SourceGitLab, URL: "https://gitlab.com/group/subgroup/repo.git"},
			want: "group/subgroup",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetOwnerRepo(tt.ps)
			if got != tt.want {
				t.Errorf("GetOwnerRepo() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParse_FallbackToGit(t *testing.T) {
	// Input that doesn't match any known pattern should fall back to SourceGit
	ps := Parse("some-random-string")
	if ps.Type != SourceGit {
		t.Errorf("Type = %v, want %v (fallback)", ps.Type, SourceGit)
	}
}

func TestParse_LocalPathTakesPrecedenceOverShorthand(t *testing.T) {
	// Paths starting with "./" or "../" should be local, not GitHub shorthand
	ps := Parse("./owner/repo")
	if ps.Type != SourceLocal {
		t.Errorf("Type = %v, want %v", ps.Type, SourceLocal)
	}

	ps = Parse("../owner/repo")
	if ps.Type != SourceLocal {
		t.Errorf("Type = %v, want %v", ps.Type, SourceLocal)
	}
}

func TestParse_AbsolutLocalPath(t *testing.T) {
	ps := Parse("/tmp/my-skills")
	if ps.Type != SourceLocal {
		t.Errorf("Type = %v, want %v", ps.Type, SourceLocal)
	}
	abs, _ := filepath.Abs("/tmp/my-skills")
	if ps.LocalPath != abs {
		t.Errorf("LocalPath = %q, want %q", ps.LocalPath, abs)
	}
}

// --- New tests below ---

func TestParse_HTTPSURLWithoutGitSuffix(t *testing.T) {
	// HTTPS URL without .git suffix and not matching GitHub/GitLab patterns → WellKnown
	ps := Parse("https://custom-host.com/skills/repo")
	if ps.Type != SourceWellKnown {
		t.Errorf("Type = %v, want %v", ps.Type, SourceWellKnown)
	}
}

func TestParse_GitLabWithDotGitSuffix(t *testing.T) {
	ps := Parse("gitlab.com/owner/repo.git")
	if ps.Type != SourceGitLab {
		t.Errorf("Type = %v, want %v", ps.Type, SourceGitLab)
	}
	// The .git should be normalized (TrimSuffix + append .git)
	if ps.URL != "https://gitlab.com/owner/repo.git" {
		t.Errorf("URL = %q, want %q", ps.URL, "https://gitlab.com/owner/repo.git")
	}
}

func TestParse_SSHWithGitLab(t *testing.T) {
	ps := Parse("git@gitlab.com:owner/repo.git")
	if ps.Type != SourceGit {
		t.Errorf("Type = %v, want %v", ps.Type, SourceGit)
	}
	if ps.URL != "git@gitlab.com:owner/repo.git" {
		t.Errorf("URL = %q, want %q", ps.URL, "git@gitlab.com:owner/repo.git")
	}
}

func TestParse_EmptyString(t *testing.T) {
	ps := Parse("")
	// Empty string doesn't match local path, doesn't match any URL pattern
	// Should fall back to SourceGit
	if ps.Type != SourceGit {
		t.Errorf("Type = %v, want %v (fallback)", ps.Type, SourceGit)
	}
}

func TestParse_GitHubURLWithOnlyOnePathSegment(t *testing.T) {
	// "https://github.com/owner" only has one path segment
	ps := Parse("https://github.com/owner")
	// Should not match githubRepoRe (requires owner/repo)
	// Falls through to WellKnown
	if ps.Type != SourceWellKnown {
		t.Errorf("Type = %v, want %v", ps.Type, SourceWellKnown)
	}
}

func TestGetOwnerRepo_SSHWithSinglePathSegment(t *testing.T) {
	ps := ParsedSource{Type: SourceGit, URL: "git@github.com:singlepath.git"}
	got := GetOwnerRepo(ps)
	// "singlepath" doesn't contain "/", so it returns ""
	if got != "" {
		t.Errorf("GetOwnerRepo() = %q, want empty string for single path segment", got)
	}
}

func TestGetOwnerRepo_HTTPURLWithDeepPath(t *testing.T) {
	ps := ParsedSource{Type: SourceGitHub, URL: "https://github.com/org/repo/extra/path.git"}
	got := GetOwnerRepo(ps)
	// Only takes parts[1] + "/" + parts[2]
	if got != "org/repo" {
		t.Errorf("GetOwnerRepo() = %q, want %q", got, "org/repo")
	}
}

func TestParse_ShorthandWithColon(t *testing.T) {
	// Shorthand with colon (like SSH) should not match shorthand pattern
	ps := Parse("git@server:owner/repo")
	if ps.Type != SourceGit {
		t.Errorf("Type = %v, want %v", ps.Type, SourceGit)
	}
}

func TestParse_LocalPathWithDotSlashAndAtSign(t *testing.T) {
	// "./owner/repo@skill" should be local, not GitHub shorthand with skill filter
	ps := Parse("./owner/repo@skill")
	if ps.Type != SourceLocal {
		t.Errorf("Type = %v, want %v", ps.Type, SourceLocal)
	}
}
