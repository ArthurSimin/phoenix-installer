package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ArthurSimin/phoenix-installer/internal/assets"
)

// AssembleAppDir turns an unpacked `files/` tree into the AppDir layout
// appimagetool expects.
func AssembleAppDir(filesRoot, version, arch, dst string) (string, error) {
	exe, err := linuxExecutable(filesRoot)
	if err != nil {
		return "", err
	}

	usr := filepath.Join(dst, "usr")
	for _, part := range []string{"bin", "lib", "share"} {
		src := filepath.Join(filesRoot, part)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		if err := copyTree(src, filepath.Join(usr, part)); err != nil {
			return "", err
		}
	}

	// Package 2.0.2 can put the executable at the files/ root.
	exePath := filepath.Join(usr, "bin", exe)
	if _, err := os.Stat(exePath); err != nil {
		if err := copyFile(filepath.Join(filesRoot, exe), exePath, 0o755); err != nil {
			return "", err
		}
	}

	appRun := "#!/bin/sh\nhere=\"$(dirname \"$(readlink -f \"$0\")\")\"\nexec \"$here/usr/bin/" + exe + "\" \"$@\"\n"
	if err := writeExecutable(filepath.Join(dst, "AppRun"), appRun); err != nil {
		return "", err
	}

	iconName := "com.discord.libdiscord.png"
	iconDst := filepath.Join(dst, iconName)
	if icon, err := findIcon(filesRoot); err == nil {
		if err := copyFile(icon, iconDst, 0o644); err != nil {
			return "", err
		}
	} else if err := os.WriteFile(iconDst, assets.IconPNG, 0o644); err != nil {
		// Phoenix 2.0.101321+ dropped the packaged icon/desktop files.
		// AppImage and desktop entries still need an icon.
		return "", err
	}
	_ = os.Remove(filepath.Join(dst, ".DirIcon"))
	if err := os.Symlink(iconName, filepath.Join(dst, ".DirIcon")); err != nil {
		return "", err
	}

	desktop := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Discord Phoenix
GenericName=Internet Messenger
Comment=All-in-one voice and text chat for gamers that's free, secure, and works on both your desktop and phone.
Exec=%s %%u
Icon=com.discord.libdiscord
StartupWMClass=com.discord.libdiscord
Categories=Network;InstantMessaging;
StartupNotify=true
Terminal=false
X-AppImage-Version=%s
`, exe, version)
	if err := os.WriteFile(filepath.Join(dst, "com.discord.libdiscord.desktop"), []byte(desktop), 0o644); err != nil {
		return "", err
	}
	return dst, nil
}

func linuxExecutable(filesRoot string) (string, error) {
	dir := filepath.Join(filesRoot, "bin")
	entries, err := os.ReadDir(dir)
	if err != nil {
		// Package 2.0.2 can put the executable at the root.
		dir = filesRoot
		entries, err = os.ReadDir(dir)
		if err != nil {
			return "", err
		}
	}
	for _, want := range []string{"discord-phoenix", "DiscordDevelopment", "Discord"} {
		for _, entry := range entries {
			if entry.Name() == want && !entry.IsDir() {
				return want, nil
			}
		}
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.Contains(entry.Name(), "Discord") {
			return entry.Name(), nil
		}
	}
	return "", fmt.Errorf("no Phoenix executable in %s", dir)
}

func findIcon(filesRoot string) (string, error) {
	patterns := []string{
		filepath.Join(filesRoot, "share", "icons", "hicolor", "*", "apps", "com.discord.libdiscord.png"),
		filepath.Join(filesRoot, "share", "icons", "*", "*", "apps", "*.png"),
		filepath.Join(filesRoot, "*.png"),
	}
	for _, pattern := range patterns {
		matches, _ := filepath.Glob(pattern)
		if len(matches) > 0 {
			return matches[0], nil
		}
	}
	return "", fmt.Errorf("no icon in %s", filesRoot)
}
