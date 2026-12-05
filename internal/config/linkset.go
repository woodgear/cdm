package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/woodgear/cdm/pkg/types"
)

// validateLinkSets rejects link sets that could produce ambiguous or
// escaping paths. Entries are joined under sourceRoot and every target root,
// so they must stay relative and inside those roots.
func validateLinkSets(sets []types.LinkSet) error {
	for i, set := range sets {
		if strings.TrimSpace(set.SourceRoot) == "" {
			return fmt.Errorf("linkSets[%d]: sourceRoot is required", i)
		}
		if !isRootedPath(set.SourceRoot) {
			return fmt.Errorf("linkSets[%d]: sourceRoot %q must be absolute or start with ~", i, set.SourceRoot)
		}
		if len(set.TargetRoots) == 0 {
			return fmt.Errorf("linkSets[%d]: targetRoots is required", i)
		}
		seenRoots := make(map[string]bool, len(set.TargetRoots))
		for j, root := range set.TargetRoots {
			if !isRootedPath(root) {
				return fmt.Errorf("linkSets[%d].targetRoots[%d]: %q must be absolute or start with ~", i, j, root)
			}
			if seenRoots[root] {
				return fmt.Errorf("linkSets[%d].targetRoots[%d]: duplicate root %q", i, j, root)
			}
			seenRoots[root] = true
		}
		if len(set.Entries) == 0 {
			return fmt.Errorf("linkSets[%d]: entries is required", i)
		}
		seenEntries := make(map[string]bool, len(set.Entries))
		seenNames := make(map[string]string, len(set.Entries))
		for j, entry := range set.Entries {
			if err := validateLinkSetEntry(entry); err != nil {
				return fmt.Errorf("linkSets[%d].entries[%d]: %w", i, j, err)
			}
			if seenEntries[entry] {
				return fmt.Errorf("linkSets[%d].entries[%d]: duplicate entry %q", i, j, entry)
			}
			seenEntries[entry] = true
			name := filepath.Base(filepath.Clean(entry))
			if previous, ok := seenNames[name]; ok {
				return fmt.Errorf("linkSets[%d].entries[%d]: base name %q collides with entry %q", i, j, name, previous)
			}
			seenNames[name] = entry
		}
	}
	return nil
}

func validateLinkSetEntry(entry string) error {
	if strings.TrimSpace(entry) == "" {
		return fmt.Errorf("entry must not be empty")
	}
	if isRootedPath(entry) {
		return fmt.Errorf("entry %q must be relative to sourceRoot", entry)
	}
	cleaned := filepath.Clean(entry)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return fmt.Errorf("entry %q must stay inside sourceRoot", entry)
	}
	return nil
}

func isRootedPath(path string) bool {
	return strings.HasPrefix(path, "~") || filepath.IsAbs(path)
}
