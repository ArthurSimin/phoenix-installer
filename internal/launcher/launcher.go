// Package launcher writes the Linux compatibility launcher that Sunbird runs
// instead of the raw Phoenix artifact. It carries the environment switches
// that work around common GPU problems: forcing the OpenGL renderer and
// turning off hardware video acceleration.
package launcher

import (
	"errors"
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
	// SoftwareGL forces Mesa's llvmpipe renderer. Very slow, but it opens on
	// ancient GPUs whose hardware GL cannot configure the display surface.
	SoftwareGL bool
	// ForceX11 hides the Wayland display so Phoenix uses XWayland/X11. Some
	// old Intel GPUs can make an X11 GL surface but not a Wayland one.
	ForceX11 bool
}

// Any reports whether at least one switch is on.
func (o Options) Any() bool {
	return o.OpenGL || o.NoHardwareVideo || o.SoftwareGL || o.ForceX11
}

// vulkanOff returns the environment that hides Vulkan, indented for a shell
// block.
func vulkanOff(indent string) string {
	return indent + "VK_ICD_FILENAMES=/dev/null\n" +
		indent + "VK_DRIVER_FILES=/dev/null\n" +
		indent + "VK_LOADER_DRIVERS_DISABLE='*'\n" +
		indent + "export VK_ICD_FILENAMES VK_DRIVER_FILES VK_LOADER_DRIVERS_DISABLE\n"
}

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

// LegacyPaths are launchers older installer versions wrote. Enable keeps
// them working by forwarding to the current launcher.
func LegacyPaths() []string {
	if !Applies() {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{filepath.Join(home, ".local", "bin", "discord-phoenix-opengl")}
}

// IsLauncher reports whether path is this compatibility launcher or an older
// one. Discovery must not mistake a launcher for the Phoenix artifact.
func IsLauncher(path string) bool {
	cleaned := filepath.Clean(path)
	for _, p := range append([]string{Path()}, LegacyPaths()...) {
		if p != "" && filepath.Clean(p) == cleaned {
			return true
		}
	}
	return false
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
	if o.OpenGL || o.SoftwareGL {
		script += vulkanOff("")
	}
	if o.ForceX11 {
		// Forcing X11 without an X server would only hide a working Wayland
		// setup, so the whole block waits for DISPLAY.
		script += "if [ -n \"$DISPLAY\" ]; then\n"
		if !o.OpenGL && !o.SoftwareGL {
			script += vulkanOff("\t")
		}
		script += "\tunset WAYLAND_DISPLAY\n" +
			"\tWINIT_UNIX_BACKEND=x11\n" +
			"\tGDK_BACKEND=x11\n" +
			"\texport WINIT_UNIX_BACKEND GDK_BACKEND\n" +
			"fi\n"
	}
	if o.SoftwareGL {
		script += "LIBGL_ALWAYS_SOFTWARE=1\n" +
			"export LIBGL_ALWAYS_SOFTWARE\n"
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
		if !Applies() {
			return nil
		}
		return errors.New("cannot determine the home directory for the compatibility launcher")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(Content(real, o)), 0o755); err != nil {
		return err
	}
	// Sunbird may still target an older launcher path. Keep that file working
	// by forwarding it instead of deleting it out from under Sunbird.
	forward := "#!/bin/sh\nexec " + shellQuote(path) + " \"$@\"\n"
	for _, legacy := range LegacyPaths() {
		if legacy == path {
			continue
		}
		if _, err := os.Stat(legacy); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if err := os.WriteFile(legacy, []byte(forward), 0o755); err != nil {
			return err
		}
	}
	return nil
}

// Disable removes the launcher and any older one. Missing files are fine.
func Disable() error {
	paths := append([]string{Path()}, LegacyPaths()...)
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
	paths := append([]string{Path()}, LegacyPaths()...)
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
	for _, path := range append([]string{Path()}, LegacyPaths()...) {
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
