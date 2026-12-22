package object

import (
	"fmt"
	"strings"
)

type Tag struct {
	Name     string
	Version  string
	RootHash string
}

func (t Tag) URI() string {
	return fmt.Sprintf("%s:%s", t.Name, t.Version)
}

func (t Tag) String() string {
	return t.URI()
}

func (t Tag) ToMap() map[string]any {
	out := map[string]any{
		"name":    t.Name,
		"version": t.Version,
	}
	if t.RootHash != "" {
		out["root_hash"] = t.RootHash
	}
	return out
}

// ParseTag parses "<name>:<version>" (or "<name>" -> "<name>:latest") into a Tag.
func ParseTag(tagStr string) (Tag, error) {
	raw := strings.TrimSpace(tagStr)

	name, version, hasSep := strings.Cut(raw, ":")
	if !hasSep {
		version = "latest"
	}

	name = strings.TrimSpace(name)
	version = strings.TrimSpace(version)

	if name == "" || version == "" {
		return Tag{}, fmt.Errorf("invalid tag %q: expected '<name>:<version>' or '<root_hash>'", tagStr)
	}

	return Tag{
		Name:    name,
		Version: version,
	}, nil
}
