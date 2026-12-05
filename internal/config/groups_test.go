package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeGroups(t *testing.T, base, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(base, GroupsFileName), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
}

func TestLoadGroupsMissingFile(t *testing.T) {
	groups, err := LoadGroups(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if groups != nil {
		t.Fatalf("expected nil groups for missing manifest, got %+v", groups)
	}
}

func TestGroupsPathsForOrderAndMembership(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"all", "linux", "k2", "air"} {
		mkdir(t, filepath.Join(base, name))
	}
	writeGroups(t, base, `{
  "version": "1.0.0",
  "groups": [
    {"name": "all", "nodes": ["air", "k2", "kaka"]},
    {"name": "linux", "nodes": ["k2", "kaka"]},
    {"name": "k2", "nodes": ["k2"]},
    {"name": "air", "nodes": ["air"]}
  ]
}`)

	groups, err := LoadGroups(base)
	if err != nil {
		t.Fatal(err)
	}

	paths, err := groups.PathsFor(base, "k2")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		filepath.Join(base, "all"),
		filepath.Join(base, "linux"),
		filepath.Join(base, "k2"),
	}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("k2 paths = %v, want %v", paths, want)
	}

	paths, err = groups.PathsFor(base, "air")
	if err != nil {
		t.Fatal(err)
	}
	want = []string{filepath.Join(base, "all"), filepath.Join(base, "air")}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Fatalf("air paths = %v, want %v", paths, want)
	}
}

func TestGroupsPathsForUnknownNode(t *testing.T) {
	base := t.TempDir()
	mkdir(t, filepath.Join(base, "all"))
	writeGroups(t, base, `{"groups": [{"name": "all", "nodes": ["k2"]}]}`)

	groups, err := LoadGroups(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := groups.PathsFor(base, "renamed-host"); err == nil {
		t.Fatal("expected error for node that belongs to no group")
	}
}

func TestGroupsPathsForMissingDirectory(t *testing.T) {
	base := t.TempDir()
	writeGroups(t, base, `{"groups": [{"name": "linux", "nodes": ["k2"]}]}`)

	groups, err := LoadGroups(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := groups.PathsFor(base, "k2"); err == nil {
		t.Fatal("expected error for group without directory")
	}
}

func TestGroupsMissingDirectoryIsIgnoredForOtherNodes(t *testing.T) {
	base := t.TempDir()
	mkdir(t, filepath.Join(base, "all"))
	writeGroups(t, base, `{"groups": [
  {"name": "all", "nodes": ["air"]},
  {"name": "linux", "nodes": ["k2"]}
]}`)

	groups, err := LoadGroups(base)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := groups.PathsFor(base, "air")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || paths[0] != filepath.Join(base, "all") {
		t.Fatalf("paths = %v, want [%s]", paths, filepath.Join(base, "all"))
	}
}

func TestLoadGroupsRejectsDuplicateGroup(t *testing.T) {
	base := t.TempDir()
	writeGroups(t, base, `{"groups": [
  {"name": "linux", "nodes": ["k2"]},
  {"name": "linux", "nodes": ["kaka"]}
]}`)

	if _, err := LoadGroups(base); err == nil {
		t.Fatal("expected error for duplicate group name")
	}
}

func TestLoadGroupsRejectsUnknownField(t *testing.T) {
	base := t.TempDir()
	writeGroups(t, base, `{"nodes": ["k2"]}`)

	if _, err := LoadGroups(base); err == nil {
		t.Fatal("expected error for unknown field")
	}
}

func TestLoadGroupsRejectsNonElementGroupName(t *testing.T) {
	base := t.TempDir()
	writeGroups(t, base, `{"groups": [{"name": "../escape", "nodes": ["k2"]}]}`)

	if _, err := LoadGroups(base); err == nil {
		t.Fatal("expected error for group name with path separator")
	}
}

func TestGroupsPathsForDuplicateNodeInGroup(t *testing.T) {
	base := t.TempDir()
	mkdir(t, filepath.Join(base, "all"))
	writeGroups(t, base, `{"groups": [{"name": "all", "nodes": ["k2", "k2"]}]}`)

	groups, err := LoadGroups(base)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := groups.PathsFor(base, "k2")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 {
		t.Fatalf("paths = %v, want one layer", paths)
	}
}
