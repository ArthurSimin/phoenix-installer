# phoenix-installer — design

## Intent

He wants a public GitHub repo that installs Discord Phoenix and Sunbird from
one line, on Linux, Windows and macOS. The interface must match Equicord's
`EquilotlCli` — the same full-screen, arrow-key terminal menu. The installer
has to be honest about the hard requirement: unless you are a Discord
employee, Phoenix will not launch usefully without Sunbird, so the repo says
so in plain words and installs Sunbird for you.

Why: Phoenix is an internal Discord build that ships with an access gate and
no public download flow. Sunbird opens the gate and provides the plugin
runtime. Today that is a manual dance (fetch a `.distro`, decompress brotli,
rebuild an AppImage, then run Sunbird). He wants it reduced to one command
per OS.

## Facts that shape the build

- Discord's official manifest
  (`https://updates.discord.com/distributions/phoenix/manifests/latest?platform=<p>&arch=<a>&channel=development`)
  currently serves package **2.0.2**.
- Sunbird pins and supports **0.1.0.2498** (package 2.0.1) for all six desktop
  targets. Source of truth: `https://update.sunbird.tools/discord.json`
  (mirror: `https://raw.githubusercontent.com/sunbird-tools/sunbird/main/web/discord.json`).
  Installing "latest" therefore lands on the *"Discord is newer than Sunbird
  supports"* banner. The installer must prefer the pinned build.
- 2498 `.distro` URLs and SHA-256 (from Sunbird's JSON, verified against a
  real download):
  - linux-x86_64 `1c12ce8e1bc7c5b6a90bcc2de2cf85f51de03947c76538f117e437ce8fa523d7`
  - linux-aarch64 `466a3781634ec3bce500a48c5858321433b55983c0076705751013c4d832cc74`
  - windows-x86_64 `b059a27c8e245642946211e5d485df316e1b1e0dbb448ed145083e64baaab67a`
  - windows-aarch64 `2978eda4d6492d249e2dc701496cd706f685f72862fac44b800d258f881857ac`
  - macos-aarch64 `9eedabc4959cf41cc281524b5a906c52bee933d2159b320d5a0cd7a38591a982`
  - macos-x86_64 `242e19255d09481ffba82ea1ad6a69cddedbbed03d20f00e8ee74875769afb12`
- Phoenix is a brotli-compressed tar (`.distro`). `files/` inside maps to the
  app directory. On Linux it runs fine from a plain directory; Sunbird only
  requires AppImage semantics on NixOS.
- Sunbird's own third-party mirror, `dl.redeem.saarland`, serves ready
  packages and is Cloudflare-fronted (the "needs VPN / Cloudflare WARP"
  source). Its Linux x64 AppImage was downloaded and checked: it is build
  **0.1.0.2383**, older than Sunbird's 2498. That makes it an emergency
  fallback, not a default. Hashes it lists:
  - Windows x64 setup `8765fe3c1d44fa799063a2567d0f2209de42be78e48563ac92ed56d8b47ee62b`
  - Linux x64 AppImage `7e7680a32883220320924fa1b086624b41de2303f8e218d21f86723fc916d359`
  - Linux arm64 AppImage `c962cbddc1904f73245cb2223621b4421e281ad68d571da93a69e63debea225e`
  - macOS arm64 zip `0636d39d28746941e7a8f92e931888370d81e48a426f02cb155fe2bcba79ffee`
  - macOS Intel zip `fb9a8a9e15865905d78ae88c422158e76a853c5fd6a48366af86dca95fcbf936`
- `dl.qwq.sh/leaks/Phoenix/` hosts older artifacts (build 2208 AppImage,
  `DiscordPhoenixSetup.exe`, `macos-arm64.zip`). Last-resort only.
- Sunbird install entry points:
  - Linux: `curl -fsSL https://assets.sunbird.tools/plugins/sunbird-linux.sh | sh -s -- /path/to/AppImage`
  - macOS: `curl -fsSL https://assets.sunbird.tools/plugins/sunbird-macos.sh | sh -s -- "/path/to/Discord Phoenix.app"`
  - Windows: `https://github.com/sunbird-tools/sunbird/releases/latest/download/sunbird-windows-<x86_64|aarch64>.exe`, installs to `%LOCALAPPDATA%\Sunbird`.
- Sunbird's Windows launcher detects Phoenix at
  `%LOCALAPPDATA%\DiscordPhoenix\app` (its `crates/inject/src/main.rs` and
  `discord.rs`), looking for `Discord.exe` / `DiscordDevelopment.exe`.
- Equilotl's CLI is Go + Bubble Tea + lipgloss with a `?`-prefixed prompt,
  faint help line, cyan bold cursor row. That is the interface to match.

## Goals

- One command per OS installs a working Phoenix + Sunbird stack, no sudo.
- Same menu feel as Equilotl's CLI.
- Prefer Sunbird's supported build; never silently install an unsupported one.
- Survive blocked or dead sources through layered fallbacks, including our
  own frozen copies of both builds.
- Show the not-a-Discord-employee warning before doing anything.
- Be honest about mirrors and hashes; verify every Phoenix artifact, and
  Sunbird wherever it publishes a digest.

## Non-goals

- Android, iOS, or mobile patching.
- Managing Sunbird plugins (MessageLogger and friends). Sunbird owns that.
- Patching out the access gate ourselves; Sunbird does it.
- Reimplementing Sunbird's launcher or updater.
- Code-signing the binaries. SmartScreen/Gatekeeper warnings are documented.

## Anti-goals

- A GUI. He asked for the Equilotl CLI interface.
- A one-off script that rots. This is a maintained repo with pinned hashes.
- Downloading "latest Discord" and hoping Sunbird catches up.
- Requiring admin/root or writing outside the user's home.

## Approaches considered

1. **Go + Bubble Tea, one codebase, GitHub Actions release binaries, thin
   bootstrap scripts (chosen).** Matches Equilotl exactly; Go's stdlib plus a
   brotli library unpacks `.distro` on every OS; cross-compiles cleanly.
2. Shell + PowerShell with the same ANSI menu. Rejected: three codebases,
   Windows TUI is fragile, no shared source/verify logic.
3. Python single-file TUI. Rejected: Windows may not have Python, weakening
   the one-line promise.

## Design

### Distribution

- Module `github.com/ArthurSimin/phoenix-installer` (owner/name is a call, see
  below), MIT, public.
- GitHub Actions builds `phoenix-installer` for linux/windows/darwin ×
  amd64/arm64 and publishes them with a `checksums.txt` on every tag.
- Three bootstrap files:
  - `install.sh` — Linux. Detects arch, downloads the matching binary to a
    temp dir, verifies it, `exec`s it attached to the TTY.
  - `install-macos.sh` — thin macOS wrapper over the same logic.
  - `install.ps1` — Windows. Detects arch, downloads `.exe`, runs it.
- The bootstrap is both the first install and the forever entry point. It
  installs the binary to a stable per-user path
  (`${XDG_DATA_HOME:-$HOME/.local/share}/phoenix-installer/`,
  `%LOCALAPPDATA%\phoenix-installer\`,
  `~/Library/Application Support/phoenix-installer/`), replaces it when the
  release hash changes, then execs it. `--update-self` runs the same update
  from inside. A `state.json` beside the binary remembers the installed
  Phoenix version/path, the Sunbird path and the last source, so the status
  header, Repair and Uninstall still work on later runs.
- `PHOENIX_INSTALLER_BASE` overrides the raw base URL, so a fork or mirror
  can serve the same bootstraps if the main repo disappears.
- The six built binaries are also committed under `bin/` on `main`. If
  GitHub's release host is blocked, the bootstraps fall back to
  `raw.githubusercontent.com` for the same file and checksums.
- The Windows bootstrap prefers `curl.exe` (present on Windows 10 1803+),
  then `Invoke-WebRequest` with TLS 1.2 forced, then `WebClient`. This
  avoids the PowerShell 5.1 failure where GitHub's release-assets redirect
  drops the connection.
- **Archive:** the repo publishes two GitHub releases, `phoenix-2498` and
  `phoenix-2.0.2`, each carrying the six `.distro` files and a checksum file.
  That is the copy of record if Discord's CDN or Sunbird's site dies. The
  resolver uses the 2498 release as a fallback after the embedded pin; the
  2.0.2 release only when `--force-newer` is set.
- README shows one command per OS:
  ```
  # Linux
  curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh
  # macOS
  curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install-macos.sh | sh
  # Windows (PowerShell)
  irm https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.ps1 | iex
  ```

### Menu (Bubble Tea)

```
? What would you like to do?
  ▸ Install Phoenix + Sunbird (recommended)
    Install / Update Phoenix only
    Install / Update Sunbird only
    Launch Phoenix through Sunbird
    Repair
    Uninstall
    View Help
    Quit
```
- A status header shows the installed Phoenix version and Sunbird loader.
- Intro screen prints, verbatim:
  `If you're not a Discord employee you WILL need Sunbird to make it launch and work correctly.`
  plus `Unofficial. Not affiliated with Discord.`
- Non-interactive flags mirror Equilotl: `--install`, `--install-phoenix`,
  `--install-sunbird`, `--launch`, `--repair`, `--uninstall`, `--source`,
  `--url`, `--sha256`, `--phoenix-version`, `--allow-outdated`,
  `--force-newer`, `--insecure`, `--phoenix-dir`, `--appimage`, `--yes`,
  `--update-self`, `--version`, `--help`.

### Source resolution

A `Build` carries `{OS, Arch, Version, URL, SHA256, Size, Kind, Origin}` with
`Kind ∈ {DistroTar, AppImage, WindowsSetup, MacZip}`.

Auto order:
1. **Sunbird pinned** — `update.sunbird.tools/discord.json`; then raw GitHub;
   then an embedded pin (2498 full URLs + the `.distro` hashes above) so a
   dead JSON endpoint does not block the install. The URLs are immutable GCS
   objects. Kind `DistroTar`.
2. **Our archive** — the `phoenix-2498` GitHub release assets, same six files
   and hashes. The `phoenix-2.0.2` release is used only with `--force-newer`.
3. **redeem mirror** — prebuilt AppImage / Windows setup / macOS zip, with the
   pinned hashes above.
4. **qwq leak** — older artifacts, after an explicit warning that the build
   may be unsupported.
5. `--url` manual override.

Compatibility guard: read Sunbird's supported version and compare. If a build
is newer (e.g. 2.0.2) or older than supported, say so and default to the
supported build; allow "install anyway" only as an explicit choice
(`--force-newer`).

Every Phoenix download is HTTPS-only, size-checked when known, and
SHA-256-verified before unpack. A mismatch aborts and names the source.
Sunbird comes from its official endpoints: scripts are checked against
`assets.sunbird.tools/version.json` `launcher_crcs`, and Windows release
assets against the digest GitHub publishes when present. Where no published
digest exists, the installer says the artifact is unverified instead of
claiming otherwise.

Version detection: a source that declares a version (Sunbird JSON, mirror
table) is checked before download. An undeclared mirror is downloaded to a
temp file, its version read from `X-AppImage-Version`, the executable's
version resource, or `Info.plist`, and the compatibility guard runs before
install. Builds older than supported are allowed only with a clear warning
(`--allow-outdated`), because he asked for stale fallbacks.

`--url` requires `--sha256` unless `--insecure` is passed; insecure mode warns
and records that the artifact was unverified.

### Per-platform install

**Linux (AppImage default).**
- `AppImage` source: download to `~/AppImages/discord_phoenix.appimage`
  (configurable), `chmod +x`.
- `DistroTar` source: unpack `files/` to a temp AppDir (`usr/`), add
  `AppRun` + `.desktop` with `X-AppImage-Version=<version>` + icon, then build
  with `appimagetool` (fetched and pinned at build time). If that fails, fall
  back to a portable directory under `~/.local/share/discord-phoenix/` with a
  `~/.local/bin/discord-phoenix` launcher.
- Then run the Sunbird Linux script with the resulting path.
- Write `~/.local/share/applications/discord-phoenix.desktop` only if Sunbird
  does not.

**Windows.**
- `DistroTar` source: unpack `files/` to `%LOCALAPPDATA%\DiscordPhoenix\app`
  so Sunbird detects it. This avoids Discord's own interactive setup.
- `WindowsSetup` source: run the setup `.exe` and let it install; used only as
  a fallback.
- Install Sunbird by downloading the GitHub release
  `sunbird-windows-<arch>.exe` and running it.
- Builder must confirm the Windows setup exe's interactive/silent behavior
  before wiring it as a fallback.

**macOS.**
- `DistroTar` or `MacZip`: place `Discord Phoenix.app` in `/Applications` when
  writable, else `~/Applications`, and clear `com.apple.quarantine` on it.
- Run the Sunbird macOS script with the app path. Sunbird keeps its re-signed
  copy at `~/Library/Application Support/Sunbird/Sunbird.app`; the placed app
  stays the source of truth and is not replaced.

### Launch

- Linux: execute the Sunbird launcher (`~/.local/share/sunbird/sunbird`).
- macOS: `open -a Sunbird`.
- Windows: `%LOCALAPPDATA%\Sunbird\sunbird.exe`.
- After install, offer to launch.

### Uninstall / Repair

- Uninstall asks separately whether to remove Phoenix and/or Sunbird. Sunbird
  ships its own uninstallers on all three: the Linux/macOS scripts take
  `--uninstall`, and Windows runs
  `%LOCALAPPDATA%\Sunbird\sunbird.exe --uninstall`. We remove the Phoenix copy
  we placed and any menu entry we created.
- Repair re-resolves, re-verifies, reinstalls over the existing copy, and
  re-runs the Sunbird installer. Keeps user data.

### Repo layout
```
phoenix-installer/
  go.mod  main.go
  internal/tui/      Bubble Tea screens
  internal/source/   resolution, embedded pins, version compare
  internal/archive/  brotli+tar .distro unpack, zip
  internal/install/  linux.go windows.go darwin.go
  internal/sunbird/  install, uninstall, launch
  internal/verify/   sha256, size, https guards
  install.sh install-macos.sh install.ps1
  .github/workflows/release.yml
  README.md LICENSE
```

### Testing

- Unit: version comparison, source ordering with faked failures, archive
  sniffing, checksum mismatch aborts.
- CI matrix builds all six targets.
- Linux smoke test on this machine: install into a temp prefix, run
  `--install-phoenix --source <pinned>` against the real 2498 package, confirm
  the result launches and Sunbird reports `access gate: open` and plugins load.

## Calls I am making (he can correct)

- Owner/name: `ArthurSimin/phoenix-installer`, public, MIT.
- The CLI persists in a per-user app directory with `state.json`; the
  README one-liner is the forever entry point and updates it.
- Linux default is AppImage; portable directory is the fallback.
- `qwq` and `redeem` mirrors are reachable only behind a warning; builds
  older than Sunbird's supported version need `--allow-outdated`.
- "Install newer than Sunbird supports" exists only behind `--force-newer`.
- Windows Phoenix is installed by unpacking `.distro` into
  `%LOCALAPPDATA%\DiscordPhoenix\app`, not by running Discord's setup.
- Sunbird itself is fetched live and verified where Sunbird/GitHub publish a
  digest; the README says exactly that, not "everything is verified".
- A manual `--url` needs `--sha256` unless `--insecure` is passed.
- Takedown risk is accepted, with `PHOENIX_INSTALLER_BASE` for mirrors.

## What is left to the builder

- Confirm Windows `SunbirdSetup`/launcher running semantics and whether it
  needs any flags.
- Pick the exact appimagetool release + hash to pin.
- Final wording of the help/about screens and README disclaimer.
- Exact bootstrap script niceties (TTY handling, arm64 detection edge cases,
  `curl` vs `wget`).
