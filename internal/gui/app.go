// Package gui is the Equilotl-style Dear ImGui front end.
package gui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/AllenDang/giu"

	"github.com/ArthurSimin/phoenix-installer/internal/assets"
	"github.com/ArthurSimin/phoenix-installer/internal/compat"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/run"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

const warning = "If you're not a Discord employee you WILL need Sunbird to make it launch and work correctly."

const troubleshootingURL = "https://github.com/ArthurSimin/phoenix-installer#troubleshooting-qa"

// Options configures the window.
type Options struct {
	Platform model.Platform
	Resolver *source.Resolver
}

type action int

const (
	actInstallAll action = iota
	actPhoenix
	actSunbird
	actRepair
	actUninstall
	actLaunch
)

type App struct {
	mu       sync.Mutex
	platform model.Platform
	resolver *source.Resolver
	win      *giu.MasterWindow
	wayland  bool

	ready         bool
	icon          *giu.Texture
	animStart     time.Time
	reducedMotion bool
	cards         map[string]float32
	hover         map[int]float32

	sources   []model.Build
	loading   bool
	loadErr   error
	supported string

	// UI-thread only.
	selected      int
	allowNewer    bool
	allowOutdated bool
	insecure      bool
	manualURL     string
	manualSHA     string
	openGL        bool
	noHWVideo     bool
	softwareGL    bool
	forceX11      bool

	// Window chrome.
	maximized bool
	dragging  bool
	lastMouse [2]int

	// Guarded by mu.
	running       bool
	current       action
	progress      float32
	progressShown float32
	progressText  string
	logs          []string
	result        string
	err           error
	st            state.State
	confirmRemove bool
	gpuBusy       bool
}

// Run opens the window and blocks until it closes.
func Run(opts Options) error {
	if opts.Resolver == nil {
		opts.Resolver = source.New()
	}
	app := &App{
		platform:      opts.Platform,
		resolver:      opts.Resolver,
		wayland:       os.Getenv("WAYLAND_DISPLAY") != "",
		reducedMotion: os.Getenv("PHOENIX_REDUCED_MOTION") != "",
		animStart:     time.Now(),
		cards:         map[string]float32{},
		hover:         map[int]float32{},
	}
	app.reloadState()
	app.openGL = app.st.Renderer == "opengl"
	app.noHWVideo = app.st.NoHardwareVideo
	app.softwareGL = app.st.SoftwareGL
	app.forceX11 = app.st.ForceX11

	flags := giu.MasterWindowFlags(0)
	if !app.wayland {
		if runtime.GOOS == "linux" {
			glfwbackend.ForceX11()
		}
		flags |= giu.MasterWindowFlagsFrameless
	}
	if os.Getenv("PHOENIX_GUI_FLOATING") != "" {
		flags |= giu.MasterWindowFlagsFloating
	}
	window := giu.NewMasterWindow("Phoenix Installer", 1180, 890, flags)
	window.SetSizeLimits(980, 890, 1600, 1200)
	app.win = window

	img, decodeErr := png.Decode(bytes.NewReader(assets.IconPNG))
	if decodeErr == nil {
		window.SetIcon(img)
	}

	window.Run(func() {
		if !app.ready {
			applyTheme(window)
			initFonts()
			if decodeErr == nil {
				giu.NewTextureFromRgba(giu.ImageToRgba(grayImage(img)), func(t *giu.Texture) {
					app.mu.Lock()
					app.icon = t
					app.mu.Unlock()
				})
			}
			app.animStart = time.Now()
			app.ready = true
			go app.refresh(app.allowNewer)
		}
		app.build()
	})
	return nil
}

func (a *App) reloadState() {
	s, _ := state.Load()
	a.mu.Lock()
	a.st = s
	a.mu.Unlock()
}

func (a *App) refresh(allowNewer bool) {
	a.mu.Lock()
	if a.loading {
		a.mu.Unlock()
		return
	}
	a.loading = true
	a.loadErr = nil
	a.mu.Unlock()

	a.resolver.AllowNewer = allowNewer
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	builds, errs := a.resolver.Candidates(ctx, a.platform)
	supported := a.resolver.SupportedVersion(ctx, a.platform.OS)

	a.mu.Lock()
	defer a.mu.Unlock()
	a.sources = builds
	a.supported = supported
	a.loading = false
	if len(builds) == 0 {
		if len(errs) > 0 {
			a.loadErr = errs[0]
		} else {
			a.loadErr = fmt.Errorf("no Phoenix sources available")
		}
	}
}

func (a *App) selection() (model.Build, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.selected >= 0 && a.selected < len(a.sources) {
		return a.sources[a.selected], false, nil
	}
	if strings.TrimSpace(a.manualURL) == "" {
		return model.Build{}, true, fmt.Errorf("enter a URL for the custom build")
	}
	if strings.TrimSpace(a.manualSHA) == "" && !a.insecure {
		return model.Build{}, true, fmt.Errorf("custom builds need a SHA-256, or allow unverified")
	}
	return model.Build{}, true, nil
}

func (a *App) start(act action) {
	a.mu.Lock()
	if a.running || a.gpuBusy {
		a.mu.Unlock()
		return
	}
	a.running = true
	a.mu.Unlock()

	build, custom, err := a.selection()
	if err != nil {
		a.mu.Lock()
		a.err = err
		a.running = false
		a.mu.Unlock()
		return
	}

	opts := run.Options{
		Platform:        a.platform,
		Resolver:        a.resolver,
		Out:             &logWriter{a: a},
		OpenGL:          a.openGL,
		NoHardwareVideo: a.noHWVideo,
		SoftwareGL:      a.softwareGL,
		ForceX11:        a.forceX11,
	}
	opts.Progress = func(stage string, done, total int64) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if total > 0 {
			a.progress = float32(done) / float32(total)
		}
		a.progressText = fmt.Sprintf("%s  %s / %s", stage, humanBytes(done), humanBytes(total))
	}
	if custom {
		opts.ManualURL = a.manualURL
		opts.ManualSHA256 = a.manualSHA
		opts.Insecure = a.insecure
	} else {
		chosen := build
		opts.Build = &chosen
		opts.AllowOutdated = a.allowOutdated || build.Origin == "redeem-mirror"
		opts.ForceNewer = a.allowNewer || build.Origin == "archive-2.0.2"
	}

	a.mu.Lock()
	a.running = true
	a.current = act
	a.progress = 0
	a.progressShown = 0
	a.progressText = "Starting..."
	a.logs = nil
	a.err = nil
	a.result = ""
	a.mu.Unlock()

	go func() {
		ctx := context.Background()
		var res run.Result
		var runErr error
		switch act {
		case actInstallAll, actRepair:
			res, runErr = run.InstallAll(ctx, opts)
		case actPhoenix:
			res, runErr = run.InstallPhoenix(ctx, opts)
		case actSunbird:
			res, runErr = run.InstallSunbird(ctx, opts)
		case actLaunch:
			runErr = run.Launch(ctx, opts)
		case actUninstall:
			runErr = run.Uninstall(ctx, opts, true, true)
		}

		a.mu.Lock()
		a.running = false
		a.err = runErr
		if runErr == nil {
			a.progress = 1
			a.progressText = "Done"
			switch act {
			case actLaunch:
				a.result = "Launched Phoenix through Sunbird."
			case actUninstall:
				a.result = "Removed Phoenix and Sunbird."
			default:
				a.result = "Phoenix " + res.PhoenixVersion + " at " + res.PhoenixPath
			}
		} else {
			a.progressText = "Failed"
		}
		a.mu.Unlock()
		a.reloadState()
	}()
}

// ----- window chrome -----

func drawGradient() {
	pos := imgui.WindowPos()
	size := imgui.WindowSize()
	max := imgui.Vec2{X: pos.X + size.X, Y: pos.Y + size.Y}
	imgui.WindowDrawList().AddRectFilledMultiColor(
		pos, max,
		giu.ColorToUint(ThemeBg1),
		giu.ColorToUint(ThemeBg1),
		giu.ColorToUint(ThemeBgCurrentWord),
		giu.ColorToUint(ThemeBg1),
	)
}

func (a *App) drawTitleBar() {
	pos := imgui.WindowPos()
	size := imgui.WindowSize()
	barH := dim(38)
	btnW := dim(46)
	dl := imgui.WindowDrawList()

	imgui.SetCursorScreenPos(imgui.Vec2{X: pos.X, Y: pos.Y})
	imgui.InvisibleButton("##titlebar", imgui.Vec2{X: size.X - btnW*3, Y: barH})
	if imgui.IsItemActive() {
		p := giu.GetMousePos()
		if !a.dragging {
			a.dragging = true
			a.lastMouse = [2]int{p.X, p.Y}
		}
		dx, dy := p.X-a.lastMouse[0], p.Y-a.lastMouse[1]
		if dx != 0 || dy != 0 {
			x, y := a.win.GetPos()
			a.win.SetPos(x+dx, y+dy)
			a.lastMouse = [2]int{p.X, p.Y}
		}
	} else {
		a.dragging = false
	}
	if imgui.IsItemHovered() && imgui.IsMouseDoubleClicked(imgui.MouseButtonLeft) {
		a.toggleMaximize()
	}

	ids := []string{"##minimize", "##maximize", "##close"}
	for i, id := range ids {
		x := pos.X + size.X - btnW*float32(3-i)
		imgui.SetCursorScreenPos(imgui.Vec2{X: x, Y: pos.Y})
		clicked := imgui.InvisibleButton(id, imgui.Vec2{X: btnW, Y: barH})
		hovered := imgui.IsItemHovered()
		if hovered {
			hoverCol := ThemeBg3
			if i == 2 {
				hoverCol = ThemeAccentRed
			}
			dl.AddRectFilled(imgui.Vec2{X: x, Y: pos.Y}, imgui.Vec2{X: x + btnW, Y: pos.Y + barH}, giu.ColorToUint(hoverCol))
		}
		mx, my, r := snap(x+btnW/2), snap(pos.Y+barH/2), dim(5)
		col := giu.ColorToUint(ThemeFg0)
		switch i {
		case 0:
			dl.AddLine(imgui.Vec2{X: mx - r, Y: my}, imgui.Vec2{X: mx + r, Y: my}, col)
		case 1:
			dl.AddRect(imgui.Vec2{X: mx - r, Y: my - r}, imgui.Vec2{X: mx + r + 1, Y: my + r + 1}, col)
		case 2:
			for d := -r; d <= r; d++ {
				dl.AddRectFilled(imgui.Vec2{X: mx + d, Y: my + d}, imgui.Vec2{X: mx + d + 1, Y: my + d + 1}, col)
				dl.AddRectFilled(imgui.Vec2{X: mx + d, Y: my - d}, imgui.Vec2{X: mx + d + 1, Y: my - d + 1}, col)
			}
		}
		if clicked {
			switch i {
			case 0:
				minimizeWindow()
			case 1:
				a.toggleMaximize()
			case 2:
				a.win.SetShouldClose(true)
			}
		}
	}

	imgui.SetCursorPos(imgui.Vec2{X: 0, Y: barH})
}

func (a *App) toggleMaximize() {
	if isWindowMaximized() {
		restoreWindow()
		a.maximized = false
		return
	}
	maximizeWindow()
	a.maximized = true
}

// ----- content -----

func (a *App) build() {
	a.mu.Lock()
	sources := append([]model.Build(nil), a.sources...)
	loading := a.loading
	loadErr := a.loadErr
	supported := a.supported
	running := a.running
	progress := a.progress
	progressText := a.progressText
	result := a.result
	appErr := a.err
	st := a.st
	icon := a.icon
	logs := append([]string(nil), a.logs...)
	confirmRemove := a.confirmRemove
	gpuBusy := a.gpuBusy
	if running {
		a.progressShown += (progress - a.progressShown) * 0.15
	}
	progressShown := a.progressShown
	a.mu.Unlock()

	// Reflect a renderer change made elsewhere once the toggle finishes. The
	// pending checkbox is left alone when Phoenix is not installed.
	if !gpuBusy && !running && st.PhoenixPath != "" {
		a.openGL = st.Renderer == "opengl"
		a.noHWVideo = st.NoHardwareVideo
		a.softwareGL = st.SoftwareGL
		a.forceX11 = st.ForceX11
	}

	if len(sources) > 0 && a.selected > len(sources) {
		a.selected = 0
	}
	if a.selected < 0 {
		a.selected = 0
	}
	if a.selected > len(sources) {
		a.selected = len(sources)
	}

	logText := ""
	if n := len(logs); n > 0 {
		if n > 200 {
			logs = logs[n-200:]
		}
		logText = strings.Join(logs, "\n")
	}

	pushed := pushGlobalStyleVars()

	hero := a.renderHero(icon, st, supported)
	notice := calloutCard(
		"Read this first",
		warning+"\nUnofficial. Not affiliated with Discord.",
		ThemeAccentYellow, ThemeBgVisualYellow, dim(90),
	)
	sourceCard := a.renderSourceSection(sources, loading, loadErr, running, gpuBusy)
	buttons := a.renderButtons(running || gpuBusy)
	status := a.renderStatus(running, progressShown, progressText, appErr, result)
	logPanel := renderLogPanel(logText)

	content := []giu.Widget{
		giu.Custom(drawGradient),
	}
	if !a.wayland {
		content = append(content, giu.Custom(a.drawTitleBar))
	}
	content = append(content,
		giu.Custom(func() {
			availW, _ := giu.GetAvailableRegion()
			contentW := availW - dim(120)
			if contentW > dim(980) {
				contentW = dim(980)
			}
			if contentW < dim(620) {
				contentW = availW
			}
			imgui.SetCursorPosX(imgui.CursorPosX() + (availW-contentW)/2)

			body := []giu.Widget{
				giu.Dummy(0, dim(10)),
				a.reveal(hero, 0),
				giu.Dummy(0, dim(6)),
				a.reveal(notice, 50),
				giu.Dummy(0, dim(6)),
				a.reveal(sourceCard, 100),
				giu.Dummy(0, dim(6)),
				a.reveal(buttons, 150),
				giu.Dummy(0, dim(4)),
				status,
			}
			if running || len(logs) > 0 {
				body = append(body, giu.Dummy(0, dim(6)), logPanel)
			}
			body = append(body,
				giu.Dummy(0, dim(4)),
				a.reveal(a.renderFooter(), 200),
				giu.Dummy(0, dim(10)),
			)

			giu.Style().
				SetColor(giu.StyleColorChildBg, color.RGBA{0, 0, 0, 0}).
				SetStyle(giu.StyleVarWindowPadding, 0, 0).
				To(giu.Child().Size(contentW, giu.Auto).Border(false).Layout(body...)).
				Build()
		}),
	)

	giu.SingleWindow().
		Flags(giu.WindowFlagsNoTitleBar | giu.WindowFlagsNoResize | giu.WindowFlagsNoMove | giu.WindowFlagsNoBringToFrontOnFocus).
		Layout(content...)
	giu.PopStyleV(pushed)

	if confirmRemove {
		giu.OpenPopup("confirm-uninstall")
		a.mu.Lock()
		a.confirmRemove = false
		a.mu.Unlock()
	}
	giu.PopupModal("confirm-uninstall").Layout(
		fontSemiBold(22).style().SetColor(giu.StyleColorText, ThemeFg1).To(giu.Label("Remove Phoenix and Sunbird?")),
		fontRegular(19).style().SetColor(giu.StyleColorText, ThemeGrey2).To(giu.Label("This removes the Phoenix copy and Sunbird. It does not touch your Discord account or message data.").Wrapped(true)),
		giu.Dummy(0, dim(12)),
		giu.Row(
			accentButton("Remove both", ThemeAccentRed, dim(180), dim(44), false, func() {
				giu.CloseCurrentPopup()
				a.start(actUninstall)
			}),
			giu.Dummy(dim(10), 0),
			secondaryButton("Cancel", dim(130), dim(44), false, func() { giu.CloseCurrentPopup() }),
		),
	)
}

func (a *App) reveal(w giu.Widget, delayMs int) giu.Widget {
	if a.reducedMotion {
		return w
	}
	return giu.Custom(func() {
		t := float32(time.Since(a.animStart).Milliseconds()-int64(delayMs)) / 340
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		ease := 1 - (1-t)*(1-t)*(1-t)
		giu.Style().SetStyleFloat(giu.StyleVarAlpha, ease).To(w).Build()
	})
}

func (a *App) renderHero(icon *giu.Texture, st state.State, supported string) giu.Widget {
	return giu.Custom(func() {
		availW, _ := giu.GetAvailableRegion()
		iconSize := dim(44)
		pos := imgui.CursorScreenPos()
		glow := imgui.Vec2{X: pos.X + availW/2, Y: pos.Y + iconSize/2}
		imgui.WindowDrawList().AddCircleFilled(glow, iconSize*0.95, giu.ColorToUint(withAlpha(ThemeAccentBlue, 0x14)))
		imgui.SetCursorPosX((availW - iconSize) / 2)
		if icon != nil {
			giu.Image(icon).Size(iconSize, iconSize).Build()
		} else {
			giu.Dummy(iconSize, iconSize).Build()
		}
		giu.Dummy(0, dim(6))
		centerText("Phoenix Installer", fontSemiBold(30), ThemeFg1, availW)
		giu.Dummy(0, dim(2))
		centerStatus(availW, supported, st)
	})
}

func (a *App) renderSourceSection(sources []model.Build, loading bool, loadErr error, running, gpuBusy bool) giu.Widget {
	rows := []giu.Widget{
		sectionHeader(
			"Select a Phoenix source",
			dim(115), dim(34),
			secondaryButton("Refresh", dim(115), dim(34), running, func() { go a.refresh(a.allowNewer) }),
		),
		giu.Dummy(0, dim(2)),
		giu.Separator(),
		giu.Dummy(0, dim(8)),
	}

	if loading {
		rows = append(rows, a.spinnerRow("Checking sources..."))
	}
	if loadErr != nil {
		rows = append(rows, fontRegular(19).style().SetColor(giu.StyleColorText, ThemeAccentRed).To(giu.Label("Could not load sources: "+loadErr.Error()).Wrapped(true)))
	}
	for i, b := range sources {
		i, b := i, b
		rows = append(rows, a.sourceRow(i, b, a.selected == i))
	}

	custom := a.selected == len(sources)
	rows = append(rows, giu.Row(
		fontRegular(18).style().To(giu.RadioButton("Custom URL", custom).OnChange(func() { a.selectIndex(len(sources)) })),
	))
	if custom {
		rows = append(rows,
			giu.Row(giu.Style().SetStyle(giu.StyleVarFramePadding, dim(10), dim(8)).To(
				giu.InputText(&a.manualURL).Size(560).Hint("https://example/full.distro"),
			)),
			giu.Row(giu.Style().SetStyle(giu.StyleVarFramePadding, dim(10), dim(8)).To(
				giu.InputText(&a.manualSHA).Size(560).Hint("sha256 (or allow unverified below)"),
			)),
		)
	}

	rows = append(rows, giu.Dummy(0, dim(4)), fontRegular(16).style().To(giu.Row(
		giu.Checkbox("Show newer builds (2.0.2)", &a.allowNewer).OnChange(func() { go a.refresh(a.allowNewer) }),
		giu.Dummy(dim(18), 0),
		giu.Checkbox("Allow older builds", &a.allowOutdated),
		giu.Dummy(dim(18), 0),
		giu.Checkbox("Allow unverified", &a.insecure),
	)))

	rows = append(rows,
		giu.Dummy(0, dim(8)),
		giu.Separator(),
		giu.Dummy(0, dim(4)),
		fontSemiBold(18).style().SetColor(giu.StyleColorText, ThemeFg1).To(giu.Label("Ancient PCs")),
		fontRegular(14).style().SetColor(giu.StyleColorText, ThemeGrey1).
			To(giu.Label("For GPUs from before Vulkan, or that cannot make a hardware surface.").Wrapped(true)),
		giu.Dummy(0, dim(2)),
	)
	switch a.platform.OS {
	case model.Linux:
		rows = append(rows, giu.Style().SetDisabled(running || gpuBusy).To(giu.Column(
			giu.Row(
				fontRegular(16).style().To(giu.Checkbox("Software rendering (CPU, very slow)", &a.softwareGL).OnChange(a.softwareGLChanged)),
				giu.Dummy(dim(26), 0),
				fontRegular(16).style().To(giu.Checkbox("Force X11 / XWayland", &a.forceX11).OnChange(a.forceX11Changed)),
			),
			giu.Row(
				fontRegular(16).style().To(giu.Checkbox("OpenGL renderer (no Vulkan)", &a.openGL).OnChange(a.toggleOpenGL)),
				giu.Dummy(dim(26), 0),
				fontRegular(16).style().To(giu.Checkbox("Hardware video off (fixes green video)", &a.noHWVideo).OnChange(a.toggleHWVideo)),
			),
		)))
		rows = append(rows, fontRegular(13).style().SetColor(giu.StyleColorText, ThemeGrey0).
			To(giu.Label("Software rendering and X11 are alternatives; turning one on turns the other off.").Wrapped(true)))
	case model.Windows:
		rows = append(rows, compatRows(
			compatRow{"Software rendering", compat.For(model.Windows, compat.SoftwareGL)},
			compatRow{"X11 hardware acceleration", compat.For(model.Windows, compat.ForceX11)},
		)...)
		rows = append(rows, fontRegular(13).style().SetColor(giu.StyleColorText, ThemeGrey0).
			To(giu.Label("No action is needed on Windows; install and launch normally. OpenGL and hardware-video are Linux-only.").Wrapped(true)))
	case model.Darwin:
		rows = append(rows, compatRows(
			compatRow{"Software rendering", compat.For(model.Darwin, compat.SoftwareGL)},
			compatRow{"X11 hardware acceleration", compat.For(model.Darwin, compat.ForceX11)},
		)...)
		rows = append(rows, fontRegular(13).style().SetColor(giu.StyleColorText, ThemeGrey0).
			To(giu.Label("A Mac without Metal cannot run Phoenix; no workaround exists.").Wrapped(true)))
	}

	return a.autoCard("source-card", ThemeBgCurrentWord, ThemeBg3, dim(18), dim(14), dim(260), rows...)
}

// autoCard measures its content and resizes the child on the next frame, so
// nothing is ever clipped by a guessed height.
func (a *App) autoCard(id string, bgColor, borderColor color.RGBA, padX, padY, fallback float32, content ...giu.Widget) giu.Widget {
	height := a.cards[id]
	if height <= 0 {
		height = fallback
	}
	return giu.Custom(func() {
		giu.Style().
			SetColor(giu.StyleColorChildBg, bgColor).
			SetColor(giu.StyleColorBorder, borderColor).
			SetStyle(giu.StyleVarWindowPadding, padX, padY).
			SetStyleFloat(giu.StyleVarChildRounding, dim(14)).
			SetStyleFloat(giu.StyleVarChildBorderSize, 1).
			To(
				giu.Child().
					Size(giu.Auto, height).
					Border(true).
					Layout(
						giu.Custom(func() {
							start := imgui.CursorPosY()
							giu.Layout(content).Build()
							end := imgui.CursorPosY()
							_, spacingY := giu.GetItemSpacing()
							h := end - start - spacingY + padY*2
							if h < 0 {
								h = 0
							}
							if math.Abs(float64(h-a.cards[id])) >= 1 {
								a.cards[id] = h
								giu.Update()
							}
						}),
					),
			).
			Build()
	})
}

func (a *App) sourceRow(index int, b model.Build, selected bool) giu.Widget {
	return giu.Custom(func() {
		start := imgui.CursorScreenPos()
		availW, _ := giu.GetAvailableRegion()
		rowH := dim(48)
		end := imgui.Vec2{X: start.X + availW, Y: start.Y + rowH}
		hovered := imgui.IsMouseHoveringRect(start, end)

		target := float32(0)
		if selected {
			target = 1
		} else if hovered {
			target = 0.5
		}
		cur := a.hover[index]
		cur += (target - cur) * 0.3
		if math.Abs(float64(cur-target)) < 0.01 {
			cur = target
		} else {
			giu.Update()
		}
		a.hover[index] = cur
		if cur > 0.01 {
			bg := withAlpha(ThemeBg3, uint8(0x1e+float32(0x92)*cur))
			imgui.WindowDrawList().AddRectFilledV(start, end, giu.ColorToUint(bg), dim(8), 0)
		}
		if selected {
			imgui.WindowDrawList().AddRectFilled(
				imgui.Vec2{X: start.X + dim(2), Y: start.Y + dim(7)},
				imgui.Vec2{X: start.X + dim(5), Y: start.Y + rowH - dim(7)},
				giu.ColorToUint(ThemeAccentYellow),
			)
		}
		giu.Row(
			fontRegular(20).style().To(giu.RadioButton("", selected).OnChange(func() { a.selectIndex(index) })),
			giu.Dummy(dim(10), 0),
			giu.Column(
				fontSemiBold(17).style().SetColor(giu.StyleColorText, ThemeFg0).To(giu.Label(b.Label())),
				fontRegular(15).style().SetColor(giu.StyleColorText, ThemeGrey1).To(giu.Label(sourceDetail(b))),
			),
		).Build()
	})
}

func (a *App) spinnerRow(text string) giu.Widget {
	return giu.Custom(func() {
		pos := imgui.CursorScreenPos()
		r := dim(7)
		center := imgui.Vec2{X: pos.X + r + dim(6), Y: pos.Y + dim(10)}
		angle := float32(time.Now().UnixNano()%int64(time.Second)) / float32(time.Second) * 2 * math.Pi
		dl := imgui.WindowDrawList()
		dl.AddCircle(center, r, giu.ColorToUint(withAlpha(ThemeAccentBlue, 0x30)))
		dot := imgui.Vec2{X: center.X + float32(math.Cos(float64(angle)))*r, Y: center.Y + float32(math.Sin(float64(angle)))*r}
		dl.AddCircleFilled(dot, dim(2.5), giu.ColorToUint(ThemeAccentBlue))
		imgui.SetCursorPosX(imgui.CursorPosX() + r*2 + dim(14))
		fontRegular(18).style().SetColor(giu.StyleColorText, ThemeGrey1).To(giu.Label(text)).Build()
		imgui.SetCursorPosX(0)
	})
}

func (a *App) renderButtons(running bool) giu.Widget {
	row1W := dim(300 + 10 + 170 + 10 + 170)
	row2W := dim(130 + 10 + 130 + 10 + 130)
	return giu.Column(
		giu.Custom(func() {
			availW, _ := giu.GetAvailableRegion()
			imgui.SetCursorPosX((availW - row1W) / 2)
			giu.Row(
				accentButton("Install Phoenix + Sunbird", ThemeFg1, dim(300), dim(44), running, func() { a.start(actInstallAll) }),
				giu.Dummy(dim(10), 0),
				secondaryButton("Phoenix only", dim(170), dim(44), running, func() { a.start(actPhoenix) }),
				giu.Dummy(dim(10), 0),
				secondaryButton("Sunbird only", dim(170), dim(44), running, func() { a.start(actSunbird) }),
			).Build()
		}),
		giu.Dummy(0, dim(8)),
		giu.Custom(func() {
			availW, _ := giu.GetAvailableRegion()
			imgui.SetCursorPosX((availW - row2W) / 2)
			giu.Row(
				secondaryButton("Repair", dim(130), dim(44), running, func() { a.start(actRepair) }),
				giu.Dummy(dim(10), 0),
				secondaryButton("Uninstall", dim(130), dim(44), running, func() {
					a.mu.Lock()
					a.confirmRemove = true
					a.mu.Unlock()
				}),
				giu.Dummy(dim(10), 0),
				secondaryButton("Launch", dim(130), dim(44), running, func() { a.start(actLaunch) }),
			).Build()
		}),
	)
}

func (a *App) renderStatus(running bool, progress float32, progressText string, appErr error, result string) giu.Widget {
	var rows []giu.Widget
	if running {
		rows = append(rows,
			giu.ProgressBar(progress).Size(-1, dim(14)).Overlay(progressText),
			giu.Dummy(0, dim(6)),
		)
	} else if progressText != "" {
		rows = append(rows, vectorText(progressText, fontRegular(16), ThemeGrey1))
	}
	if appErr != nil {
		rows = append(rows, fontRegular(19).style().SetColor(giu.StyleColorText, ThemeAccentRed).To(giu.Label("Failed: "+appErr.Error()).Wrapped(true)))
	} else if result != "" {
		rows = append(rows, fontRegular(19).style().SetColor(giu.StyleColorText, ThemeAccentGreen).To(giu.Label(result).Wrapped(true)))
	}
	if len(rows) == 0 {
		return giu.Dummy(0, 0)
	}
	return giu.Column(rows...)
}

func (a *App) renderFooter() giu.Widget {
	return giu.Custom(func() {
		availW, _ := giu.GetAvailableRegion()
		imgui.SetCursorPosX((availW - dim(460)) / 2)
		giu.Row(
			linkButton("sunbird.tools", "https://sunbird.tools/"),
			vectorText("  •  ", fontRegular(15), ThemeGrey0),
			linkButton("Archive", "https://github.com/ArthurSimin/phoenix-installer/releases/tag/phoenix-2498"),
			vectorText("  •  ", fontRegular(15), ThemeGrey0),
			linkButton("Troubleshooting", troubleshootingURL),
			vectorText("  •  ", fontRegular(15), ThemeGrey0),
			linkButton("GitHub", "https://github.com/ArthurSimin/phoenix-installer"),
		).Build()
	})
}

func renderLogPanel(logText string) giu.Widget {
	return giu.Style().
		SetColor(giu.StyleColorChildBg, ThemeBgCurrentWord).
		SetColor(giu.StyleColorBorder, ThemeBg3).
		SetStyle(giu.StyleVarWindowPadding, dim(16), dim(12)).
		SetStyleFloat(giu.StyleVarChildRounding, dim(14)).
		SetStyleFloat(giu.StyleVarChildBorderSize, 1).
		To(giu.Child().Size(giu.Auto, dim(88)).Border(true).Layout(
			fontRegular(15).style().SetColor(giu.StyleColorText, ThemeGrey1).To(giu.Label(logText).Wrapped(false)),
		))
}

type compatRow struct {
	label  string
	status compat.Status
}

func compatRows(rows ...compatRow) []giu.Widget {
	out := make([]giu.Widget, 0, len(rows)*3)
	for _, row := range rows {
		state, col := "not available", ThemeGrey1
		switch row.status.Availability {
		case compat.Available:
			state, col = "available", ThemeAccentGreen
		case compat.Automatic:
			state, col = "automatic", ThemeAccentAqua
		}
		out = append(out,
			giu.Row(
				fontSemiBold(15).style().SetColor(giu.StyleColorText, ThemeFg1).To(giu.Label(row.label+": ")),
				fontSemiBold(15).style().SetColor(giu.StyleColorText, col).To(giu.Label(state)),
			),
			fontRegular(13).style().SetColor(giu.StyleColorText, ThemeGrey1).To(giu.Label(row.status.Note).Wrapped(true)),
			giu.Dummy(0, dim(2)),
		)
	}
	return out
}

func sectionHeader(title string, buttonW, buttonH float32, button giu.Widget) giu.Widget {
	return giu.Custom(func() {
		start := imgui.CursorPos()
		availW, _ := giu.GetAvailableRegion()
		var titleH float32
		fontSemiBold(28).style().To(giu.Custom(func() { _, titleH = giu.CalcTextSize(title) })).Build()
		rowH := titleH
		if buttonH > rowH {
			rowH = buttonH
		}
		imgui.SetCursorPos(imgui.Vec2{X: start.X, Y: snap(start.Y + (rowH-titleH)/2)})
		fontSemiBold(28).style().SetColor(giu.StyleColorText, ThemeFg1).To(giu.Label(title)).Build()
		imgui.SetCursorPos(imgui.Vec2{X: start.X + availW - buttonW, Y: snap(start.Y + (rowH-buttonH)/2)})
		button.Build()
		imgui.SetCursorPos(imgui.Vec2{X: start.X, Y: snap(start.Y + rowH)})
		imgui.Dummy(imgui.Vec2{X: 0, Y: 0})
	})
}

func (a *App) toggleOpenGL() {
	a.mu.Lock()
	st := a.st
	// Before Phoenix is installed the checkbox is a preference for the next
	// install.
	if a.platform.OS != model.Linux || a.running || a.gpuBusy || st.PhoenixPath == "" {
		a.mu.Unlock()
		return
	}
	on := a.openGL
	a.gpuBusy = true
	a.err = nil
	a.mu.Unlock()

	go func() {
		opts := run.Options{
			Platform: a.platform,
			Resolver: a.resolver,
			Out:      &logWriter{a: a},
			OpenGL:   on,
		}
		_, err := run.SetOpenGL(context.Background(), opts, on)
		a.mu.Lock()
		a.err = err
		a.mu.Unlock()
		a.reloadState()
		a.mu.Lock()
		a.gpuBusy = false
		a.mu.Unlock()
	}()
}

// softwareGLChanged keeps the two Ancient PCs modes exclusive even before
// Phoenix is installed, when the checkboxes are preferences for the next
// install.
func (a *App) softwareGLChanged() {
	if a.softwareGL {
		a.forceX11 = false
	}
	a.toggleSoftwareGL()
}

func (a *App) forceX11Changed() {
	if a.forceX11 {
		a.softwareGL = false
	}
	a.toggleForceX11()
}

func (a *App) toggleSoftwareGL() {
	a.mu.Lock()
	st := a.st
	if a.platform.OS != model.Linux || a.running || a.gpuBusy || st.PhoenixPath == "" {
		a.mu.Unlock()
		return
	}
	on := a.softwareGL
	a.gpuBusy = true
	a.err = nil
	a.mu.Unlock()

	go func() {
		opts := run.Options{
			Platform:   a.platform,
			Resolver:   a.resolver,
			Out:        &logWriter{a: a},
			SoftwareGL: on,
		}
		_, err := run.SetSoftwareGL(context.Background(), opts, on)
		a.mu.Lock()
		a.err = err
		a.mu.Unlock()
		a.reloadState()
		a.mu.Lock()
		a.gpuBusy = false
		a.mu.Unlock()
	}()
}

func (a *App) toggleForceX11() {
	a.mu.Lock()
	st := a.st
	if a.platform.OS != model.Linux || a.running || a.gpuBusy || st.PhoenixPath == "" {
		a.mu.Unlock()
		return
	}
	on := a.forceX11
	a.gpuBusy = true
	a.err = nil
	a.mu.Unlock()

	go func() {
		opts := run.Options{
			Platform: a.platform,
			Resolver: a.resolver,
			Out:      &logWriter{a: a},
			ForceX11: on,
		}
		_, err := run.SetForceX11(context.Background(), opts, on)
		a.mu.Lock()
		a.err = err
		a.mu.Unlock()
		a.reloadState()
		a.mu.Lock()
		a.gpuBusy = false
		a.mu.Unlock()
	}()
}

func (a *App) toggleHWVideo() {
	a.mu.Lock()
	st := a.st
	if a.platform.OS != model.Linux || a.running || a.gpuBusy || st.PhoenixPath == "" {
		a.mu.Unlock()
		return
	}

	noHW := a.noHWVideo
	a.gpuBusy = true
	a.err = nil
	a.mu.Unlock()

	go func() {
		opts := run.Options{
			Platform:        a.platform,
			Resolver:        a.resolver,
			Out:             &logWriter{a: a},
			NoHardwareVideo: noHW,
		}
		_, err := run.SetHardwareVideo(context.Background(), opts, !noHW)
		a.mu.Lock()
		a.err = err
		a.mu.Unlock()
		a.reloadState()
		a.mu.Lock()
		a.gpuBusy = false
		a.mu.Unlock()
	}()
}

func (a *App) selectIndex(i int) {
	a.selected = i
	if i >= 0 && i < len(a.sources) && a.sources[i].Origin == "redeem-mirror" {
		a.allowOutdated = true
	}
}

func centerText(s string, f textFont, c color.RGBA, availW float32) {
	w := measureText(s, f)
	imgui.SetCursorPosX((availW - w) / 2)
	f.style().SetColor(giu.StyleColorText, c).To(giu.Label(s)).Build()
}

func centerStatus(availW float32, supported string, st state.State) {
	type part struct {
		s string
		c color.RGBA
	}
	parts := []part{
		{"Sunbird supports ", ThemeGrey2},
		{supportedLabel(supported), ThemeFg1},
		{"  •  ", ThemeGrey0},
		{statusLabel(st, supported), statusColor(st, supported)},
	}
	if st.Renderer == "opengl" {
		parts = append(parts, part{"  •  ", ThemeGrey0}, part{"OpenGL", ThemeAccentAqua})
	}
	if st.SoftwareGL {
		parts = append(parts, part{"  •  ", ThemeGrey0}, part{"CPU rendering", ThemeAccentYellow})
	}
	if st.ForceX11 {
		parts = append(parts, part{"  •  ", ThemeGrey0}, part{"X11", ThemeAccentYellow})
	}
	f := fontRegular(18)
	total := float32(0)
	for i, p := range parts {
		total += measureText(p.s, f)
		if i < len(parts)-1 {
			total += dim(6)
		}
	}
	x := (availW - total) / 2
	y := imgui.CursorPosY()
	for i, p := range parts {
		if i == 0 {
			imgui.SetCursorPos(imgui.Vec2{X: x, Y: y})
		} else {
			imgui.SameLine()
		}
		f.style().SetColor(giu.StyleColorText, p.c).To(giu.Label(p.s)).Build()
	}
}

func measureText(s string, f textFont) float32 {
	var w float32
	f.style().To(giu.Custom(func() { w, _ = giu.CalcTextSize(s) })).Build()
	return w
}

func supportedLabel(supported string) string {
	if supported == "" {
		return "unknown"
	}
	return supported
}

func statusLabel(s state.State, supported string) string {
	if s.PhoenixVersion == "" {
		if s.PhoenixPath != "" {
			return "installed"
		}
		return "not installed"
	}
	if supported == "" {
		return "installed"
	}
	switch model.CompareVersions(s.PhoenixVersion, supported) {
	case 0:
		return "Up to date"
	case -1:
		return "older than Sunbird"
	default:
		return "newer than Sunbird"
	}
}

func statusColor(s state.State, supported string) color.RGBA {
	if s.PhoenixVersion == "" || supported == "" {
		return ThemeGrey1
	}
	switch model.CompareVersions(s.PhoenixVersion, supported) {
	case 0:
		return ThemeAccentGreen
	case -1:
		return ThemeAccentYellow
	default:
		return ThemeAccentRed
	}
}

func sourceDetail(b model.Build) string {
	host := ""
	if u, err := url.Parse(b.URL); err == nil {
		host = u.Host
	}
	version := b.Version
	if version == "" {
		version = "unknown version"
	}
	return fmt.Sprintf("%s  •  %s  •  %s", version, host, kindName(b.Kind))
}

func kindName(k model.Kind) string {
	switch k {
	case model.AppImage:
		return "AppImage"
	case model.WindowsSetup:
		return "Windows installer"
	case model.MacZip:
		return "macOS zip"
	default:
		return "distro package"
	}
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func grayImage(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			l := uint8((299*r + 587*g + 114*bl) / 1000 >> 8)
			out.SetRGBA(x, y, color.RGBA{R: l, G: l, B: l, A: uint8(a >> 8)})
		}
	}
	return out
}

type logWriter struct{ a *App }

func (w *logWriter) Write(p []byte) (int, error) {
	w.a.mu.Lock()
	defer w.a.mu.Unlock()
	for _, line := range strings.Split(string(p), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		w.a.logs = append(w.a.logs, line)
	}
	if len(w.a.logs) > 500 {
		w.a.logs = w.a.logs[len(w.a.logs)-500:]
	}
	return len(p), nil
}
