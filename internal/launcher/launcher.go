// Package launcher writes the Linux compatibility launcher that Sunbird runs
// instead of the raw Phoenix artifact. It carries the environment switches
// that work around common GPU problems: forcing the OpenGL renderer and
// turning off hardware video acceleration.
package launcher

import (
	"os"
	"path/filepath"
	"runtime"
)

// Options selects which compatibility switches the launcher exports.
type Options struct {
	// OpenGL hides Vulkan so Phoenix's gpui_wgpu falls back to OpenGL.
	OpenGL bool
	// NoHardwareVideo forces incoming video off the GPU decode/import path,
	// which fixes green camera and screen-share frames on some drivers.
	NoHardwareVideo bool
}

// Any reports whether at least one switch is on.
func (o Options) Any() bool { return o.OpenGL || o.NoHardwareVideo }

// Applies reports whether the launcher is meaningful on this platform.
func Applies() bool { return runtime.GOOS == "linux" }

// Path is the launcher Sunbird should point at.
func Path() string {
	if !Applies() {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "bin", "discord-phoenix-launcher")
}

// legacyPaths are launchers older installer versions wrote; Enable and
// Disable clean them up.
func legacyPaths() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{filepath.Join(home, ".local", "bin", "discord-phoenix-opengl")}
}

// Content is the launcher script that applies the switches and execs real.
func Content(real string, o Options) string {
	q := shellQuote(real)
	script := "#!/bin/sh\n" +
		"# Phoenix compatibility launcher, written by phoenix-installer.\n" +
		"if [ ! -e " + q + " ]; then\n" +
		"\tprintf 'discord-phoenix-launcher: Phoenix is missing at %s\\n' " + q + " >&2\n" +
		"\texit 1\n" +
		"fi\n"
	if o.OpenGL {
		script += "VK_ICD_FILENAMES=/dev/null\n" +
			"VK_DRIVER_FILES=/dev/null\n" +
			"VK_LOADER_DRIVERS_DISABLE='*'\n" +
			"export VK_ICD_FILENAMES VK_DRIVER_FILES VK_LOADER_DRIVERS_DISABLE\n"
	}
	if o.NoHardwareVideo {
		script += "DISCORD_DESKTOP_VIDEO_FORCE_UNSUPPORTED=1\n" +
			"DISCORD_DESKTOP_VIDEO_READBACK=1\n" +
			"export DISCORD_DESKTOP_VIDEO_FORCE_UNSUPPORTED DISCORD_DESKTOP_VIDEO_READBACK\n"
	}
	script += "exec " + q + " \"$@\"\n"
	return script
}

// Enable writes the launcher pointing at real with the given switches and
// removes any older launcher.
func Enable(real string, o Options) error {
	path := Path()
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(Content(real, o)), 0o755); err != nil {
		return err
	}
	for _, legacy := range legacyPaths() {
		if legacy == path {
			continue
		}
		_ = os.Remove(legacy)
	}
	return nil
}

// Disable removes the launcher and any older one. Missing files are fine.
func Disable() error {
	paths := append([]string{Path()}, legacyPaths()...)
	for _, path := range paths {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Enabled reports whether any launcher exists.
func Enabled() bool {
	paths := append([]string{Path()}, legacyPaths()...)
	for _, path := range paths {
		if path == "" {
			continue
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

// LaunchPath returns what to hand Sunbird: the current launcher, an older
// launcher left by a previous version, or the real artifact.
func LaunchPath(real string) string {
	for _, path := range append([]string{Path()}, legacyPaths()...) {
		if path == "" {
			continue
		}
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return real
}

// shellQuote wraps s in single quotes for /bin/sh, escaping embedded quotes.
func shellQuote(s string) string {
	out := make([]byte, 0, len(s)+2)
	out = append(out, '\'')
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' {
			out = append(out, '\'', '\\', '\'', '\'')
			continue
		}
		out = append(out, s[i])
	}
	out = append(out, '\'')
	return string(out)
}
