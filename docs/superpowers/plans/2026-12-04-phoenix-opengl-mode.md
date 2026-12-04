# Phoenix OpenGL Mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a Linux-only "OpenGL mode" that makes Phoenix run on its OpenGL backend by hiding Vulkan from its process, exposed as a CLI flag, a TUI menu action, and a GUI control in 0.3.0.

**Architecture:** A new `internal/opengl` package writes a small launcher (`~/.local/bin/discord-phoenix-opengl`) that exports `VK_ICD_FILENAMES=/dev/null`, `VK_DRIVER_FILES=/dev/null`, `VK_LOADER_DRIVERS_DISABLE='*'` and execs the real Phoenix artifact. `internal/run` points Sunbird at that launcher when the mode is on, and `state` records it. CLI/TUI/GUI only expose the control on Linux.

**Tech Stack:** Go 1.27, existing `internal/run`/`internal/state`/`internal/sunbird`, Bubble Tea TUI, giu GUI.

**Spec:** `docs/superpowers/specs/2026-12-04-phoenix-opengl-mode-design.md`

## Global Constraints

- Linux only. On other platforms `--opengl` prints a warning and is ignored; no wrapper is written; the TUI/GUI control is not shown.
- Wrapper path: `~/.local/bin/discord-phoenix-opengl`, mode `0755`.
- Wrapper exports exactly: `VK_ICD_FILENAMES=/dev/null`, `VK_DRIVER_FILES=/dev/null`, `VK_LOADER_DRIVERS_DISABLE='*'`, then `exec <real>` `"$@"`.
- Wrapper checks the real artifact exists first and exits with `discord-phoenix-opengl: Phoenix is missing at <real>` if not.
- The real artifact path is never modified; `state.PhoenixPath` keeps it.
- `state.Renderer` is `"opengl"` when on, empty otherwise.
- Never disable Vulkan for the whole session; only the launched Phoenix process gets the variables.
- Existing warning text is unchanged: `If you're not a Discord employee you WILL need Sunbird to make it launch and work correctly.`

## Review Focus

- Non-Linux platforms: no wrapper file, no menu/checkbox, `--opengl` warns and exits 0.
- Uninstall removes the wrapper and clears `Renderer`.
- `--install-sunbird` on a machine already in OpenGL mode points Sunbird back at the wrapper, not the raw artifact.
- A real path containing spaces or a single quote still execs correctly.
- Wrapper exists but the real artifact was deleted: launching fails with a clear message, not a cryptic shell error.

---

### Task 1: `internal/opengl` package

**Files:**
- Create: `internal/opengl/opengl.go`
- Test: `internal/opengl/opengl_test.go`

**Interfaces:**
- Consumes: nothing.
- Produces:
  - `func Applies() bool`
  - `func WrapperPath() string`
  - `func Content(real string) string`
  - `func Enable(real string) error`
  - `func Disable() error`
  - `func Enabled() bool`
  - `func LaunchPath(real string) string`

- [ ] **Step 1: Write the failing test**

```go
func TestEnableWritesWrapper(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	real := "/opt/Phoenix App/discord_phoenix.appimage"
	if err := Enable(real); err != nil {
		t.Fatal(err)
	}
	p := WrapperPath()
	if p != filepath.Join(home, ".local", "bin", "discord-phoenix-opengl") {
		t.Fatalf("path = %q", p)
	}
	info, err := os.Stat(p)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v err = %v", info.Mode(), err)
	}
	body, _ := os.ReadFile(p)
	for _, want := range []string{
		"VK_ICD_FILENAMES=/dev/null",
		"VK_DRIVER_FILES=/dev/null",
		"VK_LOADER_DRIVERS_DISABLE='*'",
		"Phoenix is missing at",
		`exec "/opt/Phoenix App/discord_phoenix.appimage" "$@"`,
	} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("wrapper missing %q:\n%s", want, body)
		}
	}
}

func TestDisableAndLaunchPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if Enabled() {
		t.Fatal("precondition: not enabled")
	}
	real := "/x/phoenix.appimage"
	if LaunchPath(real) != real {
		t.Fatalf("LaunchPath should return real when off")
	}
	if err := Enable(real); err != nil {
		t.Fatal(err)
	}
	if !Enabled() {
		t.Fatal("Enabled should be true")
	}
	if LaunchPath(real) != WrapperPath() {
		t.Fatalf("LaunchPath should return the wrapper when on")
	}
	if err := Disable(); err != nil {
		t.Fatal(err)
	}
	if Enabled() {
		t.Fatal("Enabled should be false after Disable")
	}
}

func TestQuoteEscapesSingleQuote(t *testing.T) {
	got := Content("/tmp/it's here/appimage")
	if !strings.Contains(got, `'/tmp/it'\''s here/appimage'`) {
		t.Fatalf("not shell-quoted: %s", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/opengl/ -run TestEnableWritesWrapper -v`
Expected: FAIL, package/function undefined.

- [ ] **Step 3: Implement `internal/opengl/opengl.go`**

`Applies()` returns `runtime.GOOS == "linux"`. `WrapperPath()` returns `""` when `!Applies()`, else `<home>/.local/bin/discord-phoenix-opengl`. `Content(real)` builds the script with `shellQuote(real)`. `Enable` does `os.MkdirAll(dir, 0o755)` then writes `Content(real)` with `0o755`. `Disable` removes the wrapper, ignoring `os.IsNotExist`. `Enabled` stats the wrapper. `LaunchPath` returns the wrapper when `Enabled()`, else `real`. `shellQuote` wraps in single quotes and rewrites `'` as `'\''`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/opengl/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/opengl
git commit -m "feat(opengl): Vulkan-hiding launcher for Linux"
```

---

### Task 2: State field

**Files:**
- Modify: `internal/state/state.go`
- Test: `internal/state/state_test.go`

**Interfaces:**
- Produces: `State.Renderer string` (json `renderer,omitempty`).

- [ ] **Step 1: Write the failing test**

Add to `state_test.go`:

```go
func TestRendererRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if err := Save(State{PhoenixPath: "/x", Renderer: "opengl"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Renderer != "opengl" {
		t.Fatalf("Renderer = %q", got.Renderer)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/state/ -run TestRendererRoundTrip -v`
Expected: FAIL, `unknown field`/zero value.

- [ ] **Step 3: Add the field**

Add `Renderer string \`json:"renderer,omitempty"\`` to `State`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/state/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/state
git commit -m "feat(state): record the renderer mode"
```

---

### Task 3: Wire OpenGL mode into `run`

**Files:**
- Modify: `internal/run/run.go`
- Test: `internal/run/run_test.go`

**Interfaces:**
- Consumes: `opengl.*`, `State.Renderer`.
- Produces:
  - `Options.OpenGL bool`
  - `func SetOpenGL(ctx context.Context, opts Options, on bool) (Result, error)`
  - `func launchPathFor(s state.State) string`

- [ ] **Step 1: Write the failing test**

```go
func TestLaunchPathFor(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	real := "/x/phoenix.appimage"
	if got := launchPathFor(state.State{PhoenixPath: real}); got != real {
		t.Fatalf("default = %q", got)
	}
	if err := opengl.Enable(real); err != nil {
		t.Fatal(err)
	}
	if got := launchPathFor(state.State{PhoenixPath: real, Renderer: "opengl"}); got != opengl.WrapperPath() {
		t.Fatalf("opengl = %q", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/run/ -run TestLaunchPathFor -v`
Expected: FAIL, undefined.

- [ ] **Step 3: Implement**

- Add `OpenGL bool` to `Options`.
- `launchPathFor(s)`: return `opengl.LaunchPath(s.PhoenixPath)` when `s.Renderer == "opengl"` and `s.PhoenixPath != ""`; else `s.PhoenixPath`.
- In `InstallPhoenix`, after a successful install and before `state.Save`, if `opengl.Applies() && opts.OpenGL`, call `opengl.Enable(installed.PhoenixPath)` and set `s.Renderer = "opengl"`.
- In `installSunbird`, after resolving `res.PhoenixPath`: if `opengl.Applies() && opts.OpenGL && s.Renderer != "opengl"`, enable the wrapper for `s.PhoenixPath` and set `s.Renderer = "opengl"`. Then call `sunbird.Install(ctx, opts.Platform, launchPathFor(s))`.
- `SetOpenGL(ctx, opts, on)`: load state; error if `s.PhoenixPath == ""` ("Phoenix is not installed yet") or `!opengl.Applies()` ("OpenGL mode is Linux-only"). On: `opengl.Enable(s.PhoenixPath)`, `s.Renderer = "opengl"`, print "OpenGL mode on; Phoenix will not use Vulkan." Off: `opengl.Disable()`, `s.Renderer = ""`, print "OpenGL mode off; Phoenix chooses its own renderer." If Sunbird is installed, re-run `sunbird.Install` with `launchPathFor(s)` and fill `res.SunbirdPath`. Save state, return `Result{PhoenixPath: s.PhoenixPath, PhoenixVersion: s.PhoenixVersion}`.
- In `Uninstall`, when `removePhoenix`, call `opengl.Disable()` and clear `s.Renderer`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/run/ ./internal/opengl/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/run
git commit -m "feat(run): OpenGL mode on install and toggle"
```

---

### Task 4: CLI flags

**Files:**
- Modify: `main.go`

**Interfaces:**
- Consumes: `run.SetOpenGL`, `run.Options.OpenGL`.
- Produces flags: `--opengl`, `--set-opengl`, `--unset-opengl`.

- [ ] **Step 1: Add flags and dispatch**

Add:
```go
openglMode  = flag.Bool("opengl", false, "Use the OpenGL renderer instead of Vulkan (Linux)")
setOpenGL   = flag.Bool("set-opengl", false, "Switch an existing install to the OpenGL renderer (Linux)")
unsetOpenGL = flag.Bool("unset-opengl", false, "Switch an existing install back to the default renderer (Linux)")
```
Set `opts.OpenGL = *openglMode`. In the action switch, before the existing cases:
```go
case *setOpenGL:
    _, err = run.SetOpenGL(ctx, opts, true)
case *unsetOpenGL:
    _, err = run.SetOpenGL(ctx, opts, false)
```
When `*openglMode` and the platform is not Linux, print `"OpenGL mode is Linux-only; ignoring --opengl"` to stderr and continue.

- [ ] **Step 2: Build**

Run: `CGO_ENABLED=0 go build -o /tmp/opencode/pi .`
Expected: builds.

- [ ] **Step 3: Commit**

```bash
git add main.go
git commit -m "feat(cli): --opengl and renderer toggles"
```

---

### Task 5: TUI menu action

**Files:**
- Modify: `internal/tui/tui.go`
- Test: `internal/tui/tui_test.go`

**Interfaces:**
- Consumes: `run.SetOpenGL`, `state.Renderer`, `Options.Run.Platform`.
- Produces: `Choice.ToggleOpenGL`, `func menuChoices(os model.OS) []Choice`, `func choiceLabel(c Choice) string`.

- [ ] **Step 1: Write the failing test**

```go
func TestMenuHidesOpenGLOnNonLinux(t *testing.T) {
	got := menuChoices(model.Windows)
	for _, c := range got {
		if c == ToggleOpenGL {
			t.Fatal("ToggleOpenGL shown on Windows")
		}
	}
	linux := menuChoices(model.Linux)
	found := false
	for _, c := range linux {
		if c == ToggleOpenGL {
			found = true
		}
	}
	if !found {
		t.Fatal("ToggleOpenGL missing on Linux")
	}
}
```

Update `TestQuit` to locate Quit through `menuChoices`:
```go
m := NewModel(Options{})
for i, c := range m.menu() {
    if c == Quit {
        m.cursor = i
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/tui/ -run TestMenuHidesOpenGLOnNonLinux -v`
Expected: FAIL, undefined.

- [ ] **Step 3: Implement**

- Add `ToggleOpenGL` to the `Choice` enum before `Help`.
- Add `menuChoices(os model.OS) []Choice` returning the fixed order and inserting `ToggleOpenGL` after `Uninstall` only when `os == model.Linux`. Add `choiceLabel`.
- Add `func (m Model) menu() []Choice { return menuChoices(m.opts.Run.Platform.OS) }` and use it for cursor bounds, Enter selection, and rendering.
- Action `ToggleOpenGL`: `on := !(loaded.Renderer == "opengl")`; `res, err := run.SetOpenGL(ctx, opts, on)`.
- Status line: append `"  •  OpenGL"` when `state.Load().Renderer == "opengl"`.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/tui/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/tui
git commit -m "feat(tui): OpenGL renderer toggle"
```

---

### Task 6: GUI control

**Files:**
- Modify: `internal/gui/app.go`

**Interfaces:**
- Consumes: `run.SetOpenGL`, `opengl.Applies`, `state.Renderer`.
- Produces: `App.openGL bool`, `App.gpuBusy bool`.

- [ ] **Step 1: Add the control**

- Add `openGL bool` to `App`; set it from `st.Renderer == "opengl"` in `reloadState`.
- In `renderSourceSection`, when `a.platform.OS == model.Linux`, append a row:
  `giu.Checkbox("Use OpenGL renderer (no Vulkan)", &a.openGL).OnChange(a.toggleOpenGL)`.
- `toggleOpenGL()`: if `st.PhoenixPath == ""`, leave it as a pending preference (applied by `start`). Otherwise run `run.SetOpenGL(context.Background(), opts, a.openGL)` on a goroutine, logging through `logWriter`, then `reloadState`.
- In `start`, set `opts.OpenGL = a.openGL`.
- Hero status: when `st.Renderer == "opengl"`, include an "OpenGL" marker.

- [ ] **Step 2: Build**

Run: `CGO_ENABLED=1 go build -o /tmp/opencode/phoenix-gui ./cmd/gui`
Expected: builds.

- [ ] **Step 3: Run the GUI on Xvfb and check the control renders**

Run: `DISPLAY=:99 ./phoenix-gui` and screenshot; confirm the checkbox appears on Linux and the window still fills correctly.
Expected: checkbox visible; no layout break.

- [ ] **Step 4: Commit**

```bash
git add internal/gui
git commit -m "feat(gui): OpenGL renderer control"
```

---

### Task 7: Docs and release

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Document the mode**

Add a section: OpenGL mode is Linux-only, for machines without working Vulkan; `--opengl` during install, `--set-opengl` / `--unset-opengl` to toggle, TUI menu and GUI checkbox; it hides Vulkan from Phoenix so its OpenGL backend is used, which also moves GPU video encode/decode to software; it is reversible.

- [ ] **Step 2: Copy the spec/plan into the repo docs** (already under `docs/superpowers/`).

- [ ] **Step 3: Run the full test suite**

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 4: Commit and tag**

```bash
git add README.md
git commit -m "docs: OpenGL mode"
git tag -a v0.3.0 -m "phoenix-installer v0.3.0"
git push origin main v0.3.0
```

- [ ] **Step 5: Verify the released binary**

Run: `curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh -s -- --version`
Expected: `phoenix-installer v0.3.0`.
