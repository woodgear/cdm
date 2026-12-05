package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ConfigFileName), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadLinkSetValid(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, `{
  "linkSets": [
    {
      "sourceRoot": "~/sm/pv/gnote/skills",
      "targetRoots": ["~/.agents/skills", "~/.claude/skills"],
      "entries": ["cong/cong-review", "coding/@mattpocock/grilling"]
    }
  ]
}`)

	cfg, err := NewLoader().Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.LinkSets) != 1 || len(cfg.LinkSets[0].Entries) != 2 {
		t.Fatalf("unexpected link sets: %+v", cfg.LinkSets)
	}
}

func TestLoadLinkSetRejectsInvalid(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{
			name:    "relative source root",
			body:    `{"sourceRoot": "skills", "targetRoots": ["~/.agents/skills"], "entries": ["a"]}`,
			wantErr: "must be absolute or start with ~",
		},
		{
			name:    "relative target root",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["agents/skills"], "entries": ["a"]}`,
			wantErr: "must be absolute or start with ~",
		},
		{
			name:    "duplicate target root",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills", "~/.agents/skills"], "entries": ["a"]}`,
			wantErr: "duplicate root",
		},
		{
			name:    "absolute entry",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills"], "entries": ["/etc/passwd"]}`,
			wantErr: "must be relative",
		},
		{
			name:    "home entry",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills"], "entries": ["~/skills/a"]}`,
			wantErr: "must be relative",
		},
		{
			name:    "escaping entry",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills"], "entries": ["../outside"]}`,
			wantErr: "must stay inside sourceRoot",
		},
		{
			name:    "duplicate entry",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills"], "entries": ["a", "a"]}`,
			wantErr: "duplicate entry",
		},
		{
			name:    "colliding base names",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills"], "entries": ["cong/review", "coding/review"]}`,
			wantErr: "collides",
		},
		{
			name:    "empty entries",
			body:    `{"sourceRoot": "~/skills", "targetRoots": ["~/.agents/skills"], "entries": []}`,
			wantErr: "entries is required",
		},
		{
			name:    "empty target roots",
			body:    `{"sourceRoot": "~/skills", "targetRoots": [], "entries": ["a"]}`,
			wantErr: "targetRoots is required",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, `{"linkSets": [`+tc.body+`]}`)

			_, err := NewLoader().Load(dir)
			if err == nil {
				t.Fatalf("expected error containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}
