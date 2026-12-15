# phoenix-installer

> **If you're not a Discord employee you WILL need Sunbird to make it launch and work correctly.**

Discord Phoenix is Discord's internal desktop build. It ships with an access gate and no public install flow. [Sunbird](https://sunbird.tools/) opens that gate and provides the plugin runtime. This installer fetches a Phoenix build, verifies it, installs it, then runs Sunbird's official installer for you.

Unofficial. Not affiliated with Discord.

## Install

**Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh
```

**macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install-macos.sh | sh
```

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.ps1 | iex
```

Each command downloads the right binary, checks its SHA-256, installs it under your user account, and opens the same arrow-key menu as [Equilotl](https://github.com/Equicord/Equilotl). No admin rights. If GitHub's release host is unreachable, the scripts fall back to the same binaries committed under `bin/`.

## Desktop app

There is also a native window with the same actions, for people who would rather not use a terminal.

![Phoenix Installer window](docs/gui.png)

```sh
# Linux
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh -s -- --gui
# macOS
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install-macos.sh | sh -s -- --gui
```

```powershell
$env:PHOENIX_INSTALLER_GUI=1
irm https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.ps1 | iex
```

GUI builds ship for Linux x64 and Windows x64. (macOS GUI builds are blocked on CI runner capacity for now; `--gui` there falls back to the terminal installer.) On other architectures the script falls back to the terminal installer. The window keeps the same source picker, compatibility toggles, progress, and log as the CLI.

## Menu

```
? What would you like to do?
  ▸ Install Phoenix + Sunbird (recommended)
    Install / Update Phoenix only
    Install / Update Sunbird only
    Launch Phoenix through Sunbird
    Ancient PCs (no Vulkan / no hardware acceleration)
    Repair
    Uninstall
    View Help
    Quit
```

Non-interactive flags: `--install`, `--install-phoenix`, `--install-sunbird`, `--launch`, `--repair`, `--uninstall`, `--source`, `--url`, `--sha256`, `--phoenix-version`, `--allow-outdated`, `--force-newer`, `--opengl`, `--set-opengl`, `--unset-opengl`, `--no-hw-video`, `--disable-hw-video`, `--enable-hw-video`, `--software-render`, `--set-software-render`, `--unset-software-render`, `--force-x11`, `--set-force-x11`, `--unset-force-x11`, `--faq`, `--insecure`, `--phoenix-dir`, `--appimage`, `--yes`, `--version`.

## Which build it installs

Sunbird's manifest currently pins and verifies **2.0.101321**. The installer follows that live manifest and checks its SHA-256; installing a newer unsupported build is how you get the *"Discord is newer than Sunbird supports"* banner.

This installer prefers Sunbird's pinned build:

1. `https://update.sunbird.tools/discord.json` (live, hashed)
2. the duplicate in Sunbird's GitHub repo
3. the 2498 pin frozen into this binary (fallback when the manifest is unreachable)
4. this repo's `phoenix-2498` release archive
5. the `dl.redeem.saarland` mirror (an older 0.1.0.2383 AppImage; needs `--allow-outdated`)
6. a URL you pass with `--url` + `--sha256`

`--force-newer` unlocks the archived 2.0.2 build. `--allow-outdated` unlocks older mirrors. The installer checks the version before it writes anything.

## What gets installed

| Platform | Phoenix | Sunbird |
| --- | --- | --- |
| Linux | `~/AppImages/discord_phoenix.appimage`, or a portable folder with a `~/.local/bin/discord-phoenix` launcher | `~/.local/share/sunbird`, menu entries |
| Windows | `%LOCALAPPDATA%\DiscordPhoenix\app` | `%LOCALAPPDATA%\Sunbird` |
| macOS | `Discord Phoenix.app` in `/Applications` or `~/Applications` | `Sunbird.app` plus a re-signed copy |

The installer itself lives in `~/.local/share/phoenix-installer`, `%LOCALAPPDATA%\phoenix-installer`, or `~/Library/Application Support/phoenix-installer`. Running the one-liner again updates it.

## Ancient PCs

The installer, the terminal menu and the desktop app all have an **Ancient PCs** section. It is visible on Linux, Windows and macOS, and only offers switches the system can actually honor.

| Workaround | Linux | Windows | macOS |
| --- | --- | --- | --- |
| Software rendering | `LIBGL_ALWAYS_SOFTWARE=1` (Mesa llvmpipe) | Automatic: Phoenix falls back to WARP | Not available: Phoenix requires Metal |
| Hardware acceleration via X11 | Hides Wayland and uses XWayland/X11 | Not available: uses DirectX | Not available: uses Metal |
| OpenGL instead of Vulkan | Hides Vulkan | Not available: uses DirectX | Not available: uses Metal |
| Hardware video off | Hides GPU video decode/import | Not wired up yet | Not wired up yet |

On Linux, each option is a checkbox in the menu/GUI and a flag on the command line. Software rendering is the last resort for a GPU whose driver cannot create a surface at all: it draws on the CPU and is very slow. Force X11 is the better first try on old Intel GPUs that work under X11 but not Wayland. Software rendering and X11 are alternatives; turning one on turns the other off. OpenGL mode can be combined with either.

```sh
# Linux: while installing
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh -s -- --install --software-render
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh -s -- --install --force-x11
# Linux: on an existing install
~/.local/share/phoenix-installer/phoenix-installer --set-software-render
~/.local/share/phoenix-installer/phoenix-installer --unset-software-render
~/.local/share/phoenix-installer/phoenix-installer --set-force-x11
~/.local/share/phoenix-installer/phoenix-installer --unset-force-x11
```

The Linux options all share one compatibility launcher at `~/.local/bin/discord-phoenix-launcher`, and Sunbird points at it. Turning one option off keeps the launcher while another is still on; it is removed (and Sunbird points back at the real Phoenix file) only when every option is off. It is reversible.

If a `--set-*` command cannot find an existing Phoenix (for example the installer's state file was removed), it looks at Sunbird's launcher, `~/AppImages/*.appimage`, and the portable install folder. Pass `--appimage /path/to/phoenix.appimage` to name it explicitly.

**Windows:** there is no supported force-WARP switch. Ancient Windows PCs work because Phoenix automatically switches to WARP (Microsoft's CPU renderer) when it cannot use a Direct3D GPU. Nothing needs to be installed or toggled for that, and the Ancient PCs section says so.

**macOS:** Phoenix requires Metal. There is no software Metal renderer and X11 is not a macOS display protocol, so the section explains that no workaround exists.

## OpenGL mode (Linux)

Phoenix renders with Vulkan first and only falls back to OpenGL when Vulkan is unavailable. On a machine without working Vulkan, that first path can crash before the fallback runs. OpenGL mode hides Vulkan from the Phoenix process, so its built-in OpenGL backend is used instead.

```sh
# while installing
curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh -s -- --install --opengl
# on an existing install
~/.local/share/phoenix-installer/phoenix-installer --set-opengl
~/.local/share/phoenix-installer/phoenix-installer --unset-opengl
```

The menu and the desktop app show the same toggle on Linux. The OpenGL backend still needs a working driver (OpenGL 3.1+ or GLES 3.0), so it is not a substitute for software rendering when the driver itself is broken. Windows and macOS use DirectX and Metal, so the option is Linux-only.

## Troubleshooting (Q&A)

**What if the gate appears ("This app isn't available for your account")?**

You might have launched Phoenix through the normal app instead of Sunbird. Launch it through Sunbird instead of normal Phoenix. If you already launched it through Sunbird, you may be hitting a Sunbird glitch — update and relaunch Sunbird.

**What's the Discord of the owner of this repo?**

`arthursimon900`

**Phoenix crashes or shows a black window and my PC has no Vulkan.**

Open **Ancient PCs** in the menu or desktop app and try **Force X11 / XWayland** first, then **Software rendering** if the window still does not appear. OpenGL mode is the other option: install with `--opengl`, or run `--set-opengl` on an existing install. On Windows there is nothing to toggle; Phoenix falls back to WARP automatically. On macOS Phoenix needs Metal, and no software renderer exists.

**A friend's screen share or camera is all green (or looks like a broken monitor).**

Open **Ancient PCs** and turn hardware video acceleration off. On the command line: install with `--no-hw-video`, or run `--disable-hw-video` on an existing install. Undo it with `--enable-hw-video`. This is Discord's GPU video path misbehaving on some drivers; software decoding fixes the green frames. (Equibop and Vesktop ship with hardware video acceleration off for the same reason.)

**Where are the fixes / how do I ask for help?**

Run `phoenix-installer --faq` to open this section, or read it at <https://github.com/ArthurSimin/phoenix-installer#troubleshooting-qa>.

**The installer fails with `no icon in .../files`.**

Phoenix 2.0.101321 removed the Linux icon files from its distro. Installer v0.3.3 looked for them and stopped; update to the latest installer, which supplies its own fallback icon.

## Archive

If Discord's CDN or Sunbird's site disappears, this repo keeps the six desktop `.distro` files for **2498** and **2.0.2** in the `phoenix-2498` and `phoenix-2.0.2` releases, with checksums. The resolver uses the 2498 archive automatically.

## Safety

- HTTPS only.
- Size and SHA-256 are checked before unpacking.
- A mismatch aborts and names the source.
- Nothing runs as root/admin.
- Sunbird comes from its official endpoints; its scripts are checked against Sunbird's published `launcher_crcs` where available.
- Manual `--url` requires `--sha256` unless you pass `--insecure`.

## Uninstall

Use the menu's **Uninstall** action, or:

```sh
# Linux / macOS
curl -fsSL https://assets.sunbird.tools/plugins/sunbird-linux.sh | sh -s -- --uninstall
# macOS uses sunbird-macos.sh
```

On Windows run `%LOCALAPPDATA%\Sunbird\sunbird.exe --uninstall`. Phoenix's own folder is removed by the menu.

## Temporary space

Unpacking Phoenix needs roughly 3 GB free. The installer uses `/tmp` only when it has room; otherwise it falls back to `~/.cache/phoenix-installer`, then `~/.phoenix-installer`. Set `PHOENIX_INSTALLER_TMP=/path/with/space` to choose a location, or `PHOENIX_INSTALLER_MIN_FREE=<bytes>` to change the free-space threshold.

## Notes

- SmartScreen and Gatekeeper will warn about unsigned binaries.
- Sunbird may ask you to sign in once on macOS because it runs a re-signed copy.
- Phoenix is an unreleased alpha. Bugs in Phoenix are not installer bugs.
- If Sunbird ever stops supporting a build, update both from the menu.

## License

MIT. See [LICENSE](LICENSE).