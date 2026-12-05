package plan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/woodgear/cdm/pkg/types"
)

func TestGenerateCopyTaskExcludesDefaultLink(t *testing.T) {
	sourceRoot := t.TempDir()
	configSource := filepath.Join(sourceRoot, "home", ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(configSource), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configSource, []byte("model = \"test\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	config := []byte(`{
  "copyIfNotExist": [
    {
      "source": "home/.codex/config.toml",
      "target": "~/.codex/config.toml"
    }
  ]
}`)
	if err := os.WriteFile(filepath.Join(sourceRoot, ".cdm.conf.json"), config, 0644); err != nil {
		t.Fatal(err)
	}

	plan, err := NewGenerator(false).Generate([]string{sourceRoot})
	if err != nil {
		t.Fatal(err)
	}

	if plan.Stats.Total != 1 || plan.Stats.CopyIfNotExist != 1 || plan.Stats.Link != 0 {
		t.Fatalf("unexpected stats: %+v", plan.Stats)
	}
	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one task, got %d", len(plan.Tasks))
	}
	task := plan.Tasks[0]
	if task.Action != types.ActionCopyIfNotExist {
		t.Fatalf("expected copy-if-not-exist task, got %s", task.Action)
	}
	if task.Source != configSource {
		t.Fatalf("unexpected task source: %s", task.Source)
	}
}

func TestPathMatchesOrContainsUsesPathBoundary(t *testing.T) {
	if !pathMatchesOrContains(".config/foo/bar", ".config/foo") {
		t.Fatal("expected child path to match")
	}
	if pathMatchesOrContains(".config/foobar", ".config/foo") {
		t.Fatal("expected sibling prefix to not match")
	}
}

func TestGenerateLinkSetsExpandsIntoEveryRoot(t *testing.T) {
	sourceRoot := t.TempDir()
	for _, name := range []string{"cong/alpha", "coding/@vendor/beta"} {
		if err := os.MkdirAll(filepath.Join(sourceRoot, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	targetA := t.TempDir()
	targetB := t.TempDir()

	config := `{
  "linkSets": [
    {
      "sourceRoot": "` + sourceRoot + `",
      "targetRoots": ["` + targetA + `", "` + targetB + `"],
      "entries": ["cong/alpha", "coding/@vendor/beta"]
    }
  ]
}`
	if err := os.WriteFile(filepath.Join(sourceRoot, ".cdm.conf.json"), []byte(config), 0644); err != nil {
		t.Fatal(err)
	}

	p, err := NewGenerator(false).Generate([]string{sourceRoot})
	if err != nil {
		t.Fatal(err)
	}

	if p.Stats.Total != 4 || p.Stats.Link != 4 {
		t.Fatalf("unexpected stats: %+v", p.Stats)
	}

	want := map[string]string{
		filepath.Join(targetA, "alpha"): filepath.Join(sourceRoot, "cong/alpha"),
		filepath.Join(targetA, "beta"):  filepath.Join(sourceRoot, "coding/@vendor/beta"),
		filepath.Join(targetB, "alpha"): filepath.Join(sourceRoot, "cong/alpha"),
		filepath.Join(targetB, "beta"):  filepath.Join(sourceRoot, "coding/@vendor/beta"),
	}
	if len(p.Tasks) != len(want) {
		t.Fatalf("expected %d tasks, got %d", len(want), len(p.Tasks))
	}
	for _, task := range p.Tasks {
		src, ok := want[task.Target]
		if !ok {
			t.Fatalf("unexpected target %s", task.Target)
		}
		if task.Source != src {
			t.Fatalf("target %s source = %s, want %s", task.Target, task.Source, src)
		}
		if task.Action != types.ActionLink {
			t.Fatalf("target %s action = %s, want link", task.Target, task.Action)
		}
	}
}

func TestGenerateLinkSetsMissingEntryFails(t *testing.T) {
	sourceRoot := t.TempDir()
	target := t.TempDir()
	config := `{
  "linkSets": [
    {
      "sourceRoot": "` + sourceRoot + `",
      "targetRoots": ["` + target + `"],
      "entries": ["missing-skill"]
    }
  ]
}`
	if err := os.WriteFile(filepath.Join(sourceRoot, ".cdm.conf.json"), []byte(config), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := NewGenerator(false).Generate([]string{sourceRoot})
	if err == nil {
		t.Fatal("expected error for missing link set entry")
	}
}
