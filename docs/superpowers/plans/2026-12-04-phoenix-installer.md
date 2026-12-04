# phoenix-installer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build and publish a Go TUI that installs Discord Phoenix plus Sunbird from one command on Linux, Windows and macOS, with archived fallbacks.

**Architecture:** A single Go binary (Bubble Tea UI) resolves a known-good Phoenix build from Sunbird's pinned manifest, verifies it, unpacks the brotli `.distro`, installs it per platform, then runs Sunbird's official installer. GitHub Releases carry cross-compiled binaries and two frozen Phoenix archives.

**Tech Stack:** Go 1.27, `github.com/charmbracelet/bubbletea`, `github.com/charmbracelet/lipgloss`, `github.com/andybalholm/brotli`, stdlib `archive/tar`, `archive/zip`, `net/http`.

**Spec:** `docs/superpowers/specs/2026-12-04-phoenix-installer-design.md`

## Global Constraints

- Owner/name: `ArthurSimin/phoenix-installer`; public; MIT.
- Phoenix primary version: `0.1.0.2498`; latest archived reference: `2.0.2`.
- Six desktop keys: `linux-x64`, `linux-arm64`, `win-x64`, `win-arm64`, `osx-x64`, `osx-arm64`.
- 2498 SHA-256 values are the six in the spec, copied verbatim.
- HTTPS only; verify size and SHA-256 before unpack; abort on mismatch.
- No sudo, no writes outside the user's home.
- Intro text verbatim: `If you're not a Discord employee you WILL need Sunbird to make it launch and work correctly.`
- Older-than-supported builds require `--allow-outdated`; newer require `--force-newer`.
- Manual `--url` requires `--sha256` unless `--insecure`.

## Review Focus

- A dead `update.sunbird.tools` must not stop install; the embedded pin and archive release must still resolve.
- A truncated or tampered download must abort before any file is written into the install target.
- A mirror that silently serves a different version must be caught by the version sniff, not trusted by filename.
- Piping `install.sh` must still hand a real TTY to the TUI.
- Uninstall must remove only what the installer placed, never a user's own Discord install.

---

### Task 1: Module, model, version compare

**Files:**
- Create: `go.mod`, `main.go`, `internal/model/model.go`, `internal/model/model_test.go`
- Create: `.gitignore`, `LICENSE`

**Interfaces:**
- Produces:
  - `type OS string` constants `Linux`, `Windows`, `Darwin`
  - `type Platform struct { OS OS; Arch string }`
  - `func Detect() (Platform, error)`; arch is `x64` or `arm64`
  - `type Kind int` constants `DistroTar`, `AppImage`, `WindowsSetup`, `MacZip`
  - `type Build struct { OS OS; Arch, Version, URL, SHA256 string; Size int64; Kind Kind; Origin string }`
  - `func (b Build) Key() string`
  - `func CompareVersions(a, b string) int`

- [ ] **Step 1: Write the failing test**

```go
func TestCompareVersions(t *testing.T) {
	cases := []struct{ a, b string; want int }{
		{"0.1.0.2498", "0.1.0.2498", 0},
		{"0.1.0.2383", "0.1.0.2498", -1},
		{"2.0.2", "0.1.0.2498", 1},
		{"nope", "0.1.0.2498", 0}, // incomparable => equal, never panic
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Fatalf("%s vs %s: got %d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestBuildKey(t *testing.T) {
	b := Build{OS: Linux, Arch: "x64"}
	if b.Key() != "linux-x64" {
		t.Fatalf("got %q", b.Key())
	}
}
```

- [ ] **Step 2: Run it and verify it fails**

Run: `go test ./internal/model -run 'TestCompareVersions|TestBuildKey' -v`
Expected: build failure, `CompareVersions` undefined.

- [ ] **Step 3: Implement the model**

Split on `.`, parse each part with `strconv.Atoi`, compare numerically. If either version has a non-number, return 0. `Key()` maps `Darwin` to `osx` (Phoenix's URL segment), otherwise uses the OS string.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/model -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add go.mod main.go internal/model .gitignore LICENSE
git commit -m "feat: add model and version comparison"
```

---

### Task 2: Pins and source resolution

**Files:**
- Create: `internal/source/source.go`, `internal/source/pins.go`, `internal/source/source_test.go`

**Interfaces:**
- Consumes: `model.Build`, `model.Platform`, `model.OS`.
- Produces:
  - `type Fetcher func(ctx context.Context, url string) ([]byte, error)`
  - `type Resolver struct { Fetch Fetcher; ArchiveBase string; AllowNewer bool }`
  - `func New() *Resolver`
  - `func (r *Resolver) Candidates(ctx context.Context, p model.Platform) ([]model.Build, []error)`
  - `func Pinned2498() map[string]model.Build`

- [ ] **Step 1: Write the failing tests**

```go
func TestPinsCoverSixDesktopTargets(t *testing.T) {
	pins := Pinned2498()
	for _, key := range []string{"linux-x64", "linux-arm64", "win-x64", "win-arm64", "osx-x64", "osx-arm64"} {
		b, ok := pins[key]
		if !ok { t.Fatalf("missing %s", key) }
		if b.Version != "0.1.0.2498" || len(b.SHA256) != 64 || b.Size <= 0 {
			t.Fatalf("bad pin %s: %+v", key, b)
		}
	}
}

func TestCandidatesFallBackWhenJSONDies(t *testing.T) {
	r := New()
	r.Fetch = func(context.Context, string) ([]byte, error) { return nil, errors.New("dead") }
	got, errs := r.Candidates(context.Background(), model.Platform{OS: model.Linux, Arch: "x64"})
	if len(got) == 0 { t.Fatal("no fallback candidates") }
	if got[0].Origin != "pin-2498" { t.Fatalf("first origin = %s", got[0].Origin) }
	if len(errs) == 0 { t.Fatal("expected recorded fetch errors") }
}

func TestCandidatesPreferLiveSunbirdJSON(t *testing.T) {
	r := New()
	r.Fetch = func(_ context.Context, url string) ([]byte, error) {
		return []byte(`{"distros":{"linux-x86_64":{"version":"0.1.0.2498","url":"https://example.test/x","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","size":1}}}`), nil
	}
	got, _ := r.Candidates(context.Background(), model.Platform{OS: model.Linux, Arch: "x64"})
	if got[0].Origin != "sunbird-pinned" || got[0].URL != "https://example.test/x" {
		t.Fatalf("first = %+v", got[0])
	}
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/source -v`
Expected: undefined symbols.

- [ ] **Step 3: Implement pins and resolution**

`pins.go` holds the six 2498 builds with full `.distro` URLs and hashes. `source.go` tries `https://update.sunbird.tools/discord.json`, then the raw GitHub copy, maps `linux-x86_64` style keys to `linux-x64` style, appends the pin, the `phoenix-2498` archive-release URL (`https://github.com/ArthurSimin/phoenix-installer/releases/download/phoenix-2498/<key>.distro`), the `phoenix-2.0.2` archive only when `AllowNewer` is true, then redeem and qwq entries marked with their origins. Return every error alongside the candidates.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/source -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/source
git commit -m "feat: add pinned Phoenix sources and fallback order"
```

---

### Task 3: Download and verify

**Files:**
- Create: `internal/verify/verify.go`, `internal/verify/verify_test.go`, `internal/source/download.go`

**Interfaces:**
- Produces:
  - `func SHA256(path string) (string, error)`
  - `func Check(path string, size int64, digest string) error`
  - `type Progress func(done, total int64)`
  - `func (r *Resolver) Download(ctx context.Context, b model.Build, dest string, p Progress) error`

- [ ] **Step 1: Write the failing tests**

```go
func TestCheckRejectsWrongSizeAndHash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.bin")
	os.WriteFile(path, []byte("hello"), 0o644)
	if err := Check(path, 5, ""); err != nil { t.Fatal(err) }
	if err := Check(path, 4, ""); err == nil { t.Fatal("wrong size accepted") }
	sum, _ := SHA256(path)
	if err := Check(path, 5, sum); err != nil { t.Fatal(err) }
	if err := Check(path, 5, strings.Repeat("0", 64)); err == nil { t.Fatal("wrong hash accepted") }
}

func TestDownloadVerifies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("hello")) }))
	defer srv.Close()
	r := New()
	b := model.Build{URL: srv.URL, Size: 5, SHA256: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"}
	dest := filepath.Join(t.TempDir(), "x")
	if err := r.Download(context.Background(), b, dest, nil); err != nil { t.Fatal(err) }
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/verify ./internal/source -run Download -v`
Expected: undefined symbols.

- [ ] **Step 3: Implement**

Stream to `dest+".part"`, hash while copying, check size and digest, then rename. Reject non-https URLs unless the host is `127.0.0.1`/`localhost` (tests). Call `Progress` as bytes arrive.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/verify ./internal/source -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/verify internal/source/download.go
git commit -m "feat: stream downloads with size and sha256 checks"
```

---

### Task 4: Distro and zip unpacking

**Files:**
- Create: `internal/archive/archive.go`, `internal/archive/archive_test.go`

**Interfaces:**
- Produces:
  - `func UnpackDistro(src, dst string) (string, error)` → returns the extracted `files/` root
  - `func UnpackZip(src, dst string) error`
  - `func VersionFromDesktop(path string) (string, error)`
  - `func SniffDistroVersion(filesRoot string, p model.Platform) (string, error)`

- [ ] **Step 1: Write the failing test**

```go
func TestUnpackDistroExtractsFilesAndSkipsTraversal(t *testing.T) {
	var buf bytes.Buffer
	bw := brotli.NewWriter(&buf)
	tw := tar.NewWriter(bw)
	add := func(name, body string) {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))})
		tw.Write([]byte(body))
	}
	add("files/bin/discord-phoenix", "bin")
	add("files/../evil", "no")
	add("delta_manifest.json", "no")
	tw.Close(); bw.Close()
	src := filepath.Join(t.TempDir(), "x.distro")
	os.WriteFile(src, buf.Bytes(), 0o644)
	root, err := UnpackDistro(src, t.TempDir())
	if err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(root, "bin", "discord-phoenix")); err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(root, "..", "evil")); err == nil { t.Fatal("traversal escaped") }
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/archive -v`
Expected: undefined symbols.

- [ ] **Step 3: Implement**

Use `brotli.NewReader`, `tar.NewReader`; skip non-files, strip `files/`, reject absolute or `..` components. `UnpackZip` uses `archive/zip` with the same path guard. `VersionFromDesktop` parses `X-AppImage-Version=`. `SniffDistroVersion` checks `share/applications/*.desktop`, `Info.plist` (via `plutil` on darwin only), and `discord-packaging.json` as available.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/archive -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/archive
git commit -m "feat: unpack brotli distro and zip archives safely"
```

---

### Task 5: State file

**Files:**
- Create: `internal/state/state.go`, `internal/state/state_test.go`

**Interfaces:**
- Produces:
  - `type State struct { PhoenixPath, PhoenixVersion, SunbirdPath, Source string }`
  - `func Dir() (string, error)`
  - `func Load() (State, error)`
  - `func Save(State) error`

- [ ] **Step 1: Write the failing test**

```go
func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	in := State{PhoenixPath: "/tmp/p", PhoenixVersion: "0.1.0.2498", SunbirdPath: "/tmp/s", Source: "pin-2498"}
	if err := Save(in); err != nil { t.Fatal(err) }
	out, err := Load()
	if err != nil { t.Fatal(err) }
	if out != in { t.Fatalf("got %+v want %+v", out, in) }
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/state -v`
Expected: undefined symbols.

- [ ] **Step 3: Implement**

`Dir()` follows `XDG_DATA_HOME` on Unix, `LOCALAPPDATA` on Windows, `~/Library/Application Support` on macOS. `Save` writes `state.json.tmp` then renames. `Load` returns a zero state when the file is absent.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/state -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/state
git commit -m "feat: persist installer state per user"
```

---

### Task 6: Platform installers

**Files:**
- Create: `internal/install/install.go`, `internal/install/linux.go`, `internal/install/windows.go`, `internal/install/darwin.go`, `internal/install/install_test.go`

**Interfaces:**
- Consumes: `model.Build`, `model.Platform`, `archive.UnpackDistro`.
- Produces:
  - `type Options struct { Platform model.Platform; Build model.Build; WorkDir, InstallDir, AppImagePath string; AllowOutdated bool }`
  - `type Result struct { PhoenixPath, PhoenixVersion string }`
  - `func Install(ctx context.Context, opts Options) (Result, error)`
  - `func appDirFromFiles(filesRoot, version, arch string) (string, error)` (Linux, exported for test as `AssembleAppDir`)

- [ ] **Step 1: Write the failing test**

```go
func TestAssembleAppDir(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "bin"), 0o755)
	os.WriteFile(filepath.Join(src, "bin", "discord-phoenix"), []byte("x"), 0o755)
	dir, err := AssembleAppDir(src, "0.1.0.2498", "x86_64", t.TempDir())
	if err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(dir, "usr", "bin", "discord-phoenix")); err != nil { t.Fatal(err) }
	body, _ := os.ReadFile(filepath.Join(dir, "com.discord.libdiscord.desktop"))
	if !strings.Contains(string(body), "X-AppImage-Version=0.1.0.2498") { t.Fatal(string(body)) }
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/install -run TestAssembleAppDir -v`
Expected: undefined.

- [ ] **Step 3: Implement**

Linux: from `DistroTar`, call `AssembleAppDir`, then `appimagetool` if found/fetched; otherwise install `AppDir/usr` under `~/.local/share/discord-phoenix/<version>` and write a `~/.local/bin/discord-phoenix` wrapper. From `AppImage`, copy to `AppImagePath`. Windows: unpack to `%LOCALAPPDATA%\DiscordPhoenix\app`. macOS: copy `Discord Phoenix.app` to `/Applications` or `~/Applications`, strip quarantine with `xattr -dr`.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/install -v`
Expected: PASS (Linux-only test).

- [ ] **Step 5: Commit**

```bash
git add internal/install
git commit -m "feat: install Phoenix per platform"
```

---

### Task 7: Sunbird install, uninstall, launch

**Files:**
- Create: `internal/sunbird/sunbird.go`, `internal/sunbird/sunbird_test.go`

**Interfaces:**
- Produces:
  - `func Install(ctx context.Context, p model.Platform, phoenixPath string) error`
  - `func Uninstall(ctx context.Context, p model.Platform) error`
  - `func Launch(ctx context.Context, p model.Platform) error`
  - `func Installed(p model.Platform) (string, bool)`

- [ ] **Step 1: Write the failing test**

```go
func TestLinuxInstallCommand(t *testing.T) {
	got := installCommand(model.Platform{OS: model.Linux, Arch: "x64"}, "/tmp/Phoenix.AppImage")
	want := []string{"sh", "-s", "--", "/tmp/Phoenix.AppImage"}
	if !slices.Equal(got[1:], want) { t.Fatalf("got %v", got) }
}

func TestWindowsInstallURL(t *testing.T) {
	got := windowsURL("arm64")
	if !strings.Contains(got, "sunbird-windows-aarch64.exe") { t.Fatal(got) }
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/sunbird -v`
Expected: undefined.

- [ ] **Step 3: Implement**

Linux/macOS: download the official `.sh` into the installer dir, run `sh script <phoenixPath>`, stream output. Windows: download the release `.exe` to `%TEMP%`, run it, wait. Uninstall uses `sh script --uninstall` or `%LOCALAPPDATA%\Sunbird\sunbird.exe --uninstall`. Launch uses `~/.local/share/sunbird/sunbird`, `open -a Sunbird`, or the Windows exe.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/sunbird -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/sunbird
git commit -m "feat: install and control Sunbird per platform"
```

---

### Task 8: Bubble Tea TUI

**Files:**
- Create: `internal/tui/tui.go`, `internal/tui/tui_test.go`
- Modify: `main.go`

**Interfaces:**
- Consumes: `source.Resolver`, `install.Install`, `sunbird.*`, `state.*`.
- Produces:
  - `type Choice int` constants `InstallAll`, `InstallPhoenix`, `InstallSunbird`, `Launch`, `Repair`, `Uninstall`, `Help`, `Quit`
  - `func Run(opts Options) error`
  - `func NewModel(opts Options) Model`
- `main.go` accepts `--install`, `--install-phoenix`, `--install-sunbird`,
  `--launch`, `--repair`, `--uninstall`, `--source`, `--url`, `--sha256`,
  `--allow-outdated`, `--force-newer`, `--insecure`, `--phoenix-dir`,
  `--yes`, `--update-self`, `--version`, `--help`.

- [ ] **Step 1: Write the failing test**

```go
func TestMenuMovesAndConfirms(t *testing.T) {
	m := NewModel(Options{})
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m2.(Model).cursor != 1 { t.Fatalf("cursor = %d", m2.(Model).cursor) }
	m3, _ := m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m3.(Model).choice != InstallPhoenix { t.Fatalf("choice = %v", m3.(Model).choice) }
}

func TestIntroWarningExact(t *testing.T) {
	if !strings.Contains(NewModel(Options{}).View(), "If you're not a Discord employee you WILL need Sunbird") {
		t.Fatal("warning missing")
	}
}
```

- [ ] **Step 2: Run and verify failure**

Run: `go test ./internal/tui -v`
Expected: undefined.

- [ ] **Step 3: Implement**

Intro screen with Enter to continue; menu with arrow keys, cyan bold cursor, faint help line, status header from state. Dispatch actions in `Update`; show a progress view during installs; show errors and a "press enter" pause. Use `lipgloss` for colors and `bubbletea` for the loop.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/tui -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tui main.go
git commit -m "feat: add Equilotl-style terminal UI"
```

---

### Task 9: Bootstraps, CI, README

**Files:**
- Create: `install.sh`, `install-macos.sh`, `install.ps1`, `.github/workflows/release.yml`, `README.md`

**Interfaces:**
- Produces release assets: `phoenix-installer-linux-amd64`, `-linux-arm64`, `-windows-amd64.exe`, `-windows-arm64.exe`, `-darwin-amd64`, `-darwin-arm64`, `checksums.txt`.

- [ ] **Step 1: Write the failing checks**

```bash
sh -n install.sh
sh -n install-macos.sh
grep -q 'If you.re not a Discord employee' README.md
grep -q 'sunbird-linux.sh' install.sh
```

- [ ] **Step 2: Run and verify failure**

Run the checks above. Expected: files missing.

- [ ] **Step 3: Implement**

`install.sh` detects `uname -s/-m`, maps to asset names, downloads to a temp dir, verifies against `checksums.txt`, installs to the per-user dir, then `exec`s it with stdin/stdout/stderr reattached to `/dev/tty`. `install-macos.sh` execs `install.sh` after checking Darwin. `install.ps1` detects `$env:PROCESSOR_ARCHITECTURE`, downloads and runs the exe. The workflow builds the six targets with `CGO_ENABLED=0`, uploads assets, and writes `checksums.txt`.

- [ ] **Step 4: Run checks**

Run: `sh -n install.sh && sh -n install-macos.sh && go build ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add install.sh install-macos.sh install.ps1 .github README.md
git commit -m "feat: add one-line bootstraps, CI and docs"
```

---

### Task 10: Publish repo, archive releases, smoke test

**Files:**
- Modify: `README.md` only if URLs change.
- Archive input: `../archive/2498/*.distro`, `../archive/2.0.2/*.distro`, `../archive/SHA256SUMS`.

- [ ] **Step 1: Verify the local archive**

Run: `cd ../archive && sha256sum -c SHA256SUMS`
Expected: every line `OK`.

- [ ] **Step 2: Create the repo and push**

Run: `gh repo create ArthurSimin/phoenix-installer --public --source . --remote origin --push`
Expected: repo URL printed.

- [ ] **Step 3: Create archive releases**

Create `phoenix-2498` and `phoenix-2.0.2` releases; upload the six `.distro` files to each plus `SHA256SUMS-<version>`.
Expected: `gh release view phoenix-2498 --json assets` lists six assets.

- [ ] **Step 4: Smoke test against the real 2498 package**

Run: `go run . --install-phoenix --source pin-2498 --phoenix-dir /tmp/phoenix-smoke --yes`
Expected: files installed, `X-AppImage-Version=0.1.0.2498` or a portable dir, exit 0.

- [ ] **Step 5: Commit README URL fixes and tag**

```bash
git add README.md
git commit -m "docs: point at published releases"
git tag v0.1.0
git push --tags
```