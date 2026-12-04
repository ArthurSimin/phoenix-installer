// Package opengl turns on Phoenix's OpenGL backend on Linux by hiding Vulkan
// from the launched process. Phoenix's renderer is Vulkan-first, so removing
// Vulkan makes wgpu take its built-in OpenGL path.
package opengl

import (
	"os"
	"path/filepath"
	"runtime"
)

// Applies reports whether OpenGL mode is meaningful on this platform. Windows
// uses D3D and macOS Metal, so the mode is Linux only.
func Applies() bool { return runtime.GOOS == "linux" }

// WrapperPath is the launcher the installer writes, or "" when the mode does
// not apply.
func WrapperPath() string {
	if !Applies() {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "bin", "discord-phoenix-opengl")
}

// Content is the launcher script that hides Vulkan and execs real.
func Content(real string) string {
	q := shellQuote(real)
	return "#!/bin/sh\n" +
		"# Phoenix OpenGL mode: hide Vulkan so gpui_wgpu takes its OpenGL path.\n" +
		"if [ ! -e " + q + " ]; then\n" +
		"\tprintf 'discord-phoenix-opengl: Phoenix is missing at %s\\n' " + q + " >&2\n" +
		"\texit 1\n" +
		"fi\n" +
		"VK_ICD_FILENAMES=/dev/null\n" +
		"VK_DRIVER_FILES=/dev/null\n" +
		"VK_LOADER_DRIVERS_DISABLE='*'\n" +
		"export VK_ICD_FILENAMES VK_DRIVER_FILES VK_LOADER_DRIVERS_DISABLE\n" +
		"exec " + q + " \"$@\"\n"
}

// Enable writes the wrapper pointing at real.
func Enable(real string) error {
	path := WrapperPath()
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(Content(real)), 0o755)
}

// Disable removes the wrapper. A missing wrapper is not an error.
func Disable() error {
	path := WrapperPath()
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Enabled reports whether the wrapper exists.
func Enabled() bool {
	path := WrapperPath()
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// LaunchPath returns what to hand Sunbird: the wrapper when the mode is on,
// otherwise real.
func LaunchPath(real string) string {
	if Enabled() {
		return WrapperPath()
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
