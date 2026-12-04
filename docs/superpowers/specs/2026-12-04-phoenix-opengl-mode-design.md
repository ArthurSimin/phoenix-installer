# Phoenix Installer — OpenGL mode (Linux)

**Status:** approved by the requester (approach A).
**Target release:** 0.3.0.

## Intent

Let someone install or run Phoenix on a Linux machine without working Vulkan by
forcing Phoenix's own OpenGL backend, through one installer option. The second
machine this is for has no Vulkan and OpenGL 3.1; Phoenix currently crashes on
its Vulkan-first path.

## Why

Phoenix's UI renderer (`gpui_wgpu`) is Vulkan-first on Linux. Only when no
Vulkan adapter can take the window does it try OpenGL:

```
No Vulkan adapter took the window's surface; trying OpenGL
```

So on a no-Vulkan machine it crashes before reaching that fallback. If Vulkan is
made invisible to Phoenix's process, wgpu finds no Vulkan adapter and takes the
OpenGL path.

## Goals

- `--opengl` turns OpenGL mode on during install / repair.
- A TUI menu action toggles OpenGL mode on an existing install.
- A GUI checkbox sets the mode; it applies to the next install and can be
  toggled once Phoenix is installed.
- `state` records the mode so the UI can show it.
- Linux only.

## Non-goals

- No general renderer picker; OpenGL is a single on/off compatibility mode.
- No OpenGL mode on Windows or macOS (they use D3D/Metal). The option is hidden
  on those platforms; `--opengl` warns and is ignored.
- No patching of Phoenix or Sunbird binaries.
- Not a session-wide Vulkan disable.

## Approaches considered

- **A. Wrapper launcher (chosen).** Write a small launcher that exports the
  Vulkan-hiding variables and `exec`s the real Phoenix artifact; point Sunbird
  at the launcher. Works with any Phoenix source (official distro and the
  redeem AppImage), and can be toggled without re-downloading Phoenix.
- **B. Bake exports into the AppImage `AppRun`.** Only applies to AppImages we
  build, toggling needs a rebuild, and the portable fallback needs its own
  change. Rejected.
- **C. User-level environment file.** Hides Vulkan from every app in the
  session and is invisible. Rejected.

## Design

### Wrapper

`~/.local/bin/discord-phoenix-opengl` (mode 0755):

```sh
#!/bin/sh
# Phoenix OpenGL mode: hide Vulkan so gpui_wgpu takes its OpenGL path.
if [ ! -e "<real phoenix artifact>" ]; then
  echo "discord-phoenix-opengl: Phoenix is missing at <real phoenix artifact>" >&2
  exit 1
fi
VK_ICD_FILENAMES=/dev/null
VK_DRIVER_FILES=/dev/null
VK_LOADER_DRIVERS_DISABLE='*'
export VK_ICD_FILENAMES VK_DRIVER_FILES VK_LOADER_DRIVERS_DISABLE
exec "<real phoenix artifact>" "$@"
```

The real artifact path is whatever `run.InstallPhoenix` installed (an AppImage
at `~/AppImages/discord_phoenix.appimage`, the redeem AppImage, or the portable
`~/.local/bin/discord-phoenix` wrapper).

### Wiring

- New package `internal/opengl` owns `Path()`, `Enable(realPath)`, `Disable()`,
  `IsEnabled()`, and the wrapper text.
- `state.State` gains `Renderer string` (`"opengl"` when on).
- `run.Options` gains `OpenGL bool`.
- When installing/repairing on Linux with `OpenGL` set, after Phoenix install:
  `opengl.Enable(realPath)`, then pass the wrapper path to `sunbird.Install`.
  Toggle off passes the real artifact path.
- `run.SetOpenGL(ctx, opts, on)` enables or disables the mode on an existing
  install and re-points Sunbird.
- `Uninstall` removes the wrapper.

### Surfaces

- `main.go`: `--opengl` (apply on install/repair); `--set-opengl` / `--unset-opengl`
  for the toggle.
- TUI menu: "Use OpenGL renderer" / "Use Vulkan renderer", shown on Linux only
  when Phoenix is installed.
- GUI: a checkbox "Use OpenGL renderer (no Vulkan)", Linux only.

## Risks and trade-offs

- Hiding Vulkan disables GPU video encode/decode; those fall back to software.
- If the machine's GL/GLES is too old, the fallback still fails; the mode is
  reversible and documented.
- Sunbird's configured Phoenix path becomes the wrapper. Its own updater
  preserves the path because it re-runs the site installer with the current
  `discord=` value.

## Testing

- Unit: wrapper text and path; `Enable`/`Disable` filesystem effects; state
  round-trip with `Renderer`; choosing wrapper vs real path.
- Manual on Linux: `--opengl --install`, then check the `discord=` line in
  `~/.local/share/sunbird/sunbird` points at the wrapper, and launch.

## Left to the builder

- Exact menu labels and GUI placement.
