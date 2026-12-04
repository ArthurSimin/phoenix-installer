package sunbird

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var discordLine = regexp.MustCompile(`(?m)^discord=['"]([^'"]+)['"]`)

// ConfiguredPhoenix returns the Phoenix path embedded in Sunbird's Linux
// launcher. Sunbird owns that value, so it is the best source when our own
// state file is missing.
func ConfiguredPhoenix() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	body, err := os.ReadFile(filepath.Join(home, ".local", "share", "sunbird", "sunbird"))
	if err != nil {
		return "", false
	}
	m := discordLine.FindSubmatch(body)
	if len(m) < 2 {
		return "", false
	}
	path := strings.TrimSpace(string(m[1]))
	if path == "" {
		return "", false
	}
	if _, err := os.Stat(path); err != nil {
		return "", false
	}
	return path, true
}
