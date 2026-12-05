package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// GroupsFileName is the manifest that declares share groups and their members.
const GroupsFileName = "groups.json"

// Group is one share group: a config layer plus the nodes that receive it.
// The layer directory is $CDM_BASE/<name>.
type Group struct {
	Name  string   `json:"name"`
	Nodes []string `json:"nodes"`
}

// Groups is the parsed groups.json manifest.
type Groups struct {
	Version string  `json:"version,omitempty"`
	Groups  []Group `json:"groups"`
}

// LoadGroups reads $CDM_BASE/groups.json.
//
// It returns (nil, nil) when the manifest does not exist, which means the
// caller should fall back to legacy share + hostname discovery.
func LoadGroups(cdmBase string) (*Groups, error) {
	path := filepath.Join(cdmBase, GroupsFileName)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read groups file %s: %w", path, err)
	}

	var groups Groups
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&groups); err != nil {
		return nil, fmt.Errorf("failed to parse groups file %s: %w", path, err)
	}
	var extra struct{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("failed to parse groups file %s: trailing data after JSON object", path)
	}

	seen := make(map[string]bool, len(groups.Groups))
	for _, group := range groups.Groups {
		if group.Name == "" {
			return nil, fmt.Errorf("failed to parse groups file %s: group with empty name", path)
		}
		if group.Name != filepath.Base(group.Name) || group.Name == "." || group.Name == ".." {
			return nil, fmt.Errorf("failed to parse groups file %s: group %q must be a single path element", path, group.Name)
		}
		if seen[group.Name] {
			return nil, fmt.Errorf("failed to parse groups file %s: duplicate group %q", path, group.Name)
		}
		seen[group.Name] = true
	}

	return &groups, nil
}

// PathsFor returns the layer directories for node, in manifest order. Later
// layers override earlier ones for the same target, so list groups from broad
// to narrow.
//
// A group that lists the node but has no directory is an error: silently
// skipping it would hide typos and layers that were never created. A node
// that belongs to no group is also an error, so a renamed host fails loudly
// instead of deploying nothing.
func (g *Groups) PathsFor(cdmBase, node string) ([]string, error) {
	var paths []string

	for _, group := range g.Groups {
		if !slices.Contains(group.Nodes, node) {
			continue
		}

		dir := filepath.Join(cdmBase, group.Name)
		info, err := os.Stat(dir)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("group %q lists node %q but its directory is missing: %s", group.Name, node, dir)
			}
			return nil, fmt.Errorf("failed to stat group directory %s: %w", dir, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("group %q path is not a directory: %s", group.Name, dir)
		}

		paths = append(paths, dir)
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("node %q is not a member of any group in %s", node, filepath.Join(cdmBase, GroupsFileName))
	}

	return paths, nil
}
