# Ancient PCs compatibility design

Date: 2026-12-06
Status: implemented

## Problem

Phoenix can fail to open on machines that predate Vulkan, or whose Linux
driver cannot create a Wayland surface. The installer had two Linux-only
switches (OpenGL and hardware-video off) hidden in a flat menu, and no way to
force CPU rendering or XWayland. Windows and macOS users saw nothing at all,
even though Windows Phoenix already has its own software fallback.

## Goals

- One **Ancient PCs** category in the terminal menu and the desktop app.
- Software rendering and X11 hardware acceleration are visible on every OS.
- Only offer switches the OS can actually honor.
- Never claim a Windows or macOS workaround exists when it does not.

## Per-OS behavior

| Option | Linux | Windows | macOS |
| --- | --- | --- | --- |
| Software rendering | `LIBGL_ALWAYS_SOFTWARE=1` + Vulkan hidden | Automatic WARP fallback; informational only | Unavailable: Phoenix requires Metal |
| Force X11 | Hide Wayland and use XWayland/X11, only when `DISPLAY` is set | Unavailable: DirectX | Unavailable: Metal |
| OpenGL renderer | Vulkan hidden | Unavailable: DirectX | Unavailable: Metal |
| Hardware video off | GPU video decode/import hidden | Not wired up yet | Not wired up yet |

`SoftwareGL` and `ForceX11` are mutually exclusive. Either can be combined
with OpenGL mode. Turning one on clears the other in both the UI and state.

## Linux launcher

All Linux switches share `~/.local/bin/discord-phoenix-launcher`. Sunbird is
pointed at that file. The launcher exports the selected environment, then
`exec`s the real Phoenix artifact.

- Vulkan is hidden for OpenGL and software rendering.
- Force X11 hides Vulkan and Wayland only inside `if [ -n "$DISPLAY" ]`, so a
  pure Wayland machine is not broken by a switch that cannot apply.
- The legacy `discord-phoenix-opengl` path is never deleted; it forwards to
  the current launcher so machines installed by older versions keep working.
- When every switch is off, the launcher is removed and Sunbird points back
  at the real artifact.

## Windows

Phoenix's renderer has its own WARP fallback: when no Direct3D adapter can be
used it draws on WARP, and when a GPU becomes available it leaves WARP. There
is no supported force-WARP environment variable, registry value, or command
line switch in Phoenix or Sunbird. Sunbird also injects the process it starts,
so a wrapper cannot reliably add renderer variables on every launch path.

The Ancient PCs section therefore reports software rendering as automatic and
X11 as unavailable. This is the honest behavior for ancient Windows PCs: they
work without a toggle.

## macOS

Phoenix uses Metal. There is no GPUI software renderer and no MoltenVK path.
X11 is not a macOS display protocol. The Ancient PCs section reports both as
unavailable and explains that Metal is required.

## State

`state.json` gains `software_gl` and `force_x11`. Uninstall clears all four
compatibility fields. A platform that cannot apply a switch never writes it
to state.

## CLI

- `--software-render`, `--set-software-render`, `--unset-software-render`
- `--force-x11`, `--set-force-x11`, `--unset-force-x11`

Passing an unavailable switch fails with the same explanation the UI shows.
Windows software rendering is the exception: it prints the automatic WARP note
and continues.