// Package compat says how each Phoenix compatibility workaround applies on a
// given desktop OS. The installer menu and the run layer share this so a
// Linux-only switch never appears as a working switch elsewhere.
package compat

import "github.com/ArthurSimin/phoenix-installer/internal/model"

// Option is one compatibility workaround.
type Option string

const (
	// OpenGL hides Vulkan so Phoenix falls back to its OpenGL renderer.
	OpenGL Option = "opengl"
	// HardwareVideo turns Phoenix's GPU video decode/import path off.
	HardwareVideo Option = "hardware-video"
	// SoftwareGL forces Mesa llvmpipe, a CPU-only OpenGL renderer.
	SoftwareGL Option = "software-gl"
	// ForceX11 hides Wayland so Phoenix uses XWayland/X11.
	ForceX11 Option = "force-x11"
)

// Availability is what the option can do on an OS.
type Availability int

const (
	// Available means the installer can turn the option on and off.
	Available Availability = iota
	// Automatic means the OS or Phoenix already does it, with nothing to set.
	Automatic
	// Unavailable means the option cannot work on this OS.
	Unavailable
)

// Status is one option's availability and a short human-readable note.
type Status struct {
	Availability Availability
	Note         string
}

// For returns how option applies on os.
func For(os model.OS, option Option) Status {
	switch option {
	case OpenGL:
		switch os {
		case model.Linux:
			return Status{Available, "Use OpenGL instead of Vulkan."}
		case model.Windows:
			return Status{Unavailable, "OpenGL mode is Linux-only; Windows Phoenix uses DirectX."}
		case model.Darwin:
			return Status{Unavailable, "OpenGL mode is Linux-only; macOS Phoenix uses Metal."}
		}
	case HardwareVideo:
		switch os {
		case model.Linux:
			return Status{Available, "Decode camera and screen-share video on the CPU."}
		case model.Windows:
			return Status{Unavailable, "The hardware-video workaround is Linux-only for now."}
		case model.Darwin:
			return Status{Unavailable, "The hardware-video workaround is Linux-only for now."}
		}
	case SoftwareGL:
		switch os {
		case model.Linux:
			return Status{Available, "Force Mesa llvmpipe: CPU drawing, very slow, but it opens on GPUs that cannot make a surface."}
		case model.Windows:
			return Status{Automatic, "Automatic: Phoenix uses WARP (Microsoft Basic Render Driver) when no Direct3D 11 GPU is available. Windows has no supported force-WARP switch."}
		case model.Darwin:
			return Status{Unavailable, "Phoenix requires Metal on macOS; there is no software renderer to force."}
		}
	case ForceX11:
		switch os {
		case model.Linux:
			return Status{Available, "Hide Wayland so Phoenix runs through XWayland/X11, which some old GPUs need for a hardware-accelerated surface."}
		case model.Windows:
			return Status{Unavailable, "X11 is a Linux display protocol; Windows Phoenix already uses DirectX hardware acceleration."}
		case model.Darwin:
			return Status{Unavailable, "X11 is a Linux display protocol; macOS Phoenix already uses Metal hardware acceleration."}
		}
	}
	return Status{Unavailable, "This compatibility option is not available on this platform."}
}
