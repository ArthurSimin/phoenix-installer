// Package run orchestrates resolve, download, install and Sunbird.
package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ArthurSimin/phoenix-installer/internal/compat"
	"github.com/ArthurSimin/phoenix-installer/internal/install"
	"github.com/ArthurSimin/phoenix-installer/internal/launcher"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
	"github.com/ArthurSimin/phoenix-installer/internal/sunbird"
	"github.com/ArthurSimin/phoenix-installer/internal/tmpdir"
)

// Options is the whole configuration for one action.
type Options struct {
	Platform        model.Platform
	Resolver        *source.Resolver
	Source          string
	ManualURL       string
	ManualSHA256    string
	PhoenixVersion  string
	Build           *model.Build
	Insecure        bool
	PhoenixDir      string
	AppImagePath    string
	AllowOutdated   bool
	ForceNewer      bool
	OpenGL          bool
	NoHardwareVideo bool
	SoftwareGL      bool
	ForceX11        bool
	WorkDir         string
	Out             io.Writer
	Progress        func(stage string, done, total int64)
}

// Result reports where things landed.
type Result struct {
	PhoenixPath    string
	PhoenixVersion string
	SunbirdPath    string
}

// InstallAll installs Phoenix, then Sunbird, then saves state.
func InstallAll(ctx context.Context, opts Options) (Result, error) {
	res, err := InstallPhoenix(ctx, opts)
	if err != nil {
		return Result{}, err
	}
	res, err = installSunbird(ctx, opts, res)
	if err != nil {
		return res, err
	}
	return res, nil
}

// InstallPhoenix resolves, verifies and installs Phoenix only.
func InstallPhoenix(ctx context.Context, opts Options) (Result, error) {
	if opts.Resolver == nil {
		opts.Resolver = source.New()
	}
	localResolver := *opts.Resolver
	localResolver.AllowNewer = opts.ForceNewer
	opts.Resolver = &localResolver
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}

	var build model.Build
	if opts.Build != nil {
		build = *opts.Build
	} else {
		chosen, err := choose(ctx, opts)
		if err != nil {
			return Result{}, err
		}
		build = chosen
	}
	if build.Version == "" && opts.PhoenixVersion != "" {
		build.Version = opts.PhoenixVersion
	}
	supported := opts.Resolver.SupportedVersion(ctx, opts.Platform.OS)
	if build.Version == "" {
		fmt.Fprintf(out, "Warning: %s does not declare a version; Sunbird may not recognise it.\n", build.Origin)
	} else {
		switch model.CompareVersions(build.Version, supported) {
		case 1:
			if !opts.ForceNewer {
				return Result{}, fmt.Errorf("%s is newer than Sunbird supports (%s); rerun with --force-newer to override", build.Version, supported)
			}
		case -1:
			if !opts.AllowOutdated {
				return Result{}, fmt.Errorf("%s is older than Sunbird supports (%s); rerun with --allow-outdated to override", build.Version, supported)
			}
		}
	}

	// Reject unsupported switches before the download, but reload state after
	// it so a setting another process changed meanwhile is not overwritten.
	if err := validateCompatOptions(opts.Platform, opts); err != nil {
		return Result{}, err
	}

	installed, err := installPhoenixArtifact(ctx, opts, build, out)
	if err != nil {
		return Result{}, err
	}

	s, _ := state.Load()
	if err := applyCompatOptions(opts.Platform, opts, out, &s); err != nil {
		return Result{}, err
	}
	s.PhoenixPath = installed.PhoenixPath
	s.PhoenixVersion = installed.PhoenixVersion
	s.Source = build.Origin
	if err := applyLauncher(installed.PhoenixPath, s); err != nil {
		return Result{}, err
	}
	if err := state.Save(s); err != nil {
		return Result{}, err
	}

	fmt.Fprintf(out, "Installed Phoenix %s at %s\n", installed.PhoenixVersion, installed.PhoenixPath)
	return Result{PhoenixPath: installed.PhoenixPath, PhoenixVersion: installed.PhoenixVersion}, nil
}

// installPhoenixArtifact downloads and installs one build. With no explicit
// work directory it tries the platform temp dir, then the user cache, then a
// home folder, moving on if a location runs out of space. Phoenix expands to
// a few gigabytes, and /tmp is often a small tmpfs.
func installPhoenixArtifact(ctx context.Context, opts Options, build model.Build, out io.Writer) (install.Result, error) {
	type attempt struct {
		label string
		open  func() (string, error)
	}

	var attempts []attempt
	if opts.WorkDir != "" {
		wd := opts.WorkDir
		attempts = append(attempts, attempt{"work dir", func() (string, error) { return wd, nil }})
	} else {
		for _, base := range tmpdir.Candidates() {
			base := base
			attempts = append(attempts, attempt{base, func() (string, error) {
				return tmpdir.NewIn(base, "phoenix-installer-")
			}})
		}
	}

	var lastErr error
	for i, at := range attempts {
		workDir, err := at.open()
		if err != nil {
			lastErr = err
			continue
		}
		res, err := installPhoenixInto(ctx, opts, build, out, workDir)
		_ = os.RemoveAll(workDir)
		if err == nil {
			return res, nil
		}
		lastErr = err
		if !tmpdir.OutOfSpace(err) || i == len(attempts)-1 {
			return install.Result{}, err
		}
		fmt.Fprintf(out, "Not enough room in %s; retrying in %s...\n", at.label, attempts[i+1].label)
		if opts.Progress != nil {
			opts.Progress("retry", 0, 0)
		}
	}
	return install.Result{}, lastErr
}

func installPhoenixInto(ctx context.Context, opts Options, build model.Build, out io.Writer, workDir string) (install.Result, error) {
	dest := filepath.Join(workDir, "downloads", build.Key()+"-"+build.Version+extension(build.URL))
	fmt.Fprintf(out, "Downloading Phoenix %s from %s...\n", build.Label(), build.Origin)
	if err := opts.Resolver.Download(ctx, build, dest, func(done, total int64) {
		if opts.Progress != nil {
			opts.Progress("download", done, total)
		}
	}); err != nil {
		return install.Result{}, err
	}

	if opts.Progress != nil {
		opts.Progress("install", 0, 0)
	}
	return install.Install(ctx, install.Options{
		Platform:     opts.Platform,
		Build:        build,
		Artifact:     dest,
		WorkDir:      workDir,
		InstallDir:   opts.PhoenixDir,
		AppImagePath: opts.AppImagePath,
	})
}

// InstallSunbird installs Sunbird for an existing Phoenix.
func InstallSunbird(ctx context.Context, opts Options) (Result, error) {
	return installSunbird(ctx, opts, Result{})
}

func installSunbird(ctx context.Context, opts Options, res Result) (Result, error) {
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	s, _ := state.Load()
	if res.PhoenixPath == "" {
		res.PhoenixPath = s.PhoenixPath
		res.PhoenixVersion = s.PhoenixVersion
	}
	if !fileExists(res.PhoenixPath) {
		if p := discoverPhoenix(opts); p != "" {
			res.PhoenixPath = p
		}
	}
	if !fileExists(res.PhoenixPath) {
		return res, errors.New("could not find the installed Phoenix; install it first or pass --appimage <path>")
	}

	// The launcher must target the path we just resolved, not whatever was
	// in (or missing from) saved state.
	if err := applyCompatOptions(opts.Platform, opts, out, &s); err != nil {
		return res, err
	}
	s.PhoenixPath = res.PhoenixPath
	s.PhoenixVersion = res.PhoenixVersion
	if err := applyLauncher(res.PhoenixPath, s); err != nil {
		return res, err
	}
	launch := launchPathFor(s)

	fmt.Fprintln(out, "Installing Sunbird...")
	if err := sunbird.Install(ctx, opts.Platform, launch); err != nil {
		return res, err
	}
	if path, ok := sunbird.Installed(opts.Platform); ok {
		res.SunbirdPath = path
		s.SunbirdPath = path
		fmt.Fprintf(out, "Sunbird is ready at %s\n", path)
	} else {
		fmt.Fprintln(out, "Sunbird installer finished; launcher not found in the usual place.")
	}
	if err := state.Save(s); err != nil {
		return res, err
	}
	return res, nil
}

// discoverPhoenix finds an installed Phoenix when state has no usable path.
// Sunbird's launcher is authoritative; then the usual install locations.
func discoverPhoenix(opts Options) string {
	var candidates []string
	if opts.AppImagePath != "" {
		candidates = append(candidates, opts.AppImagePath)
	}
	if p, ok := sunbird.ConfiguredPhoenix(); ok {
		candidates = append(candidates, p)
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, "AppImages", "discord_phoenix.appimage"),
			filepath.Join(home, ".local", "bin", "discord-phoenix"),
		)
		if m, _ := filepath.Glob(filepath.Join(home, "AppImages", "*.appimage")); len(m) > 0 {
			sort.Strings(m)
			candidates = append(candidates, m...)
		}
		if m, _ := filepath.Glob(filepath.Join(home, ".local", "share", "discord-phoenix", "*", "bin", "discord-phoenix")); len(m) > 0 {
			sort.Strings(m)
			candidates = append(candidates, m...)
		}
	}
	for _, p := range candidates {
		// A compatibility launcher is not the artifact; using it would make
		// the new launcher exec itself (or delete its own target).
		if launcher.IsLauncher(p) {
			continue
		}
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

type compatChange struct {
	option compat.Option
	on     bool
	set    func(*state.State)
}

func compatChanges(opts Options) []compatChange {
	return []compatChange{
		{compat.OpenGL, opts.OpenGL, func(s *state.State) { s.Renderer = "opengl" }},
		{compat.HardwareVideo, opts.NoHardwareVideo, func(s *state.State) { s.NoHardwareVideo = true }},
		{compat.SoftwareGL, opts.SoftwareGL, func(s *state.State) {
			s.SoftwareGL = true
			s.ForceX11 = false
		}},
		{compat.ForceX11, opts.ForceX11, func(s *state.State) {
			s.ForceX11 = true
			s.SoftwareGL = false
		}},
	}
}

// validateCompatOptions rejects switches this platform cannot honor before an
// install downloads anything.
func validateCompatOptions(p model.Platform, opts Options) error {
	if opts.SoftwareGL && opts.ForceX11 {
		return errors.New("software rendering and X11 are alternatives; choose one")
	}
	for _, c := range compatChanges(opts) {
		if !c.on {
			continue
		}
		if st := compat.For(p.OS, c.option); st.Availability == compat.Unavailable {
			return errors.New(st.Note)
		}
	}
	return nil
}

// applyCompatOptions records the compatibility switches requested for an
// install. Options the platform cannot honor are errors; Windows software
// rendering is automatic, so it explains that instead of changing state.
func applyCompatOptions(p model.Platform, opts Options, out io.Writer, s *state.State) error {
	if err := validateCompatOptions(p, opts); err != nil {
		return err
	}
	for _, c := range compatChanges(opts) {
		if !c.on {
			continue
		}
		st := compat.For(p.OS, c.option)
		switch st.Availability {
		case compat.Available:
			c.set(s)
		case compat.Automatic:
			fmt.Fprintln(out, st.Note)
		}
	}
	return nil
}

// compatOptions is the launcher configuration a saved state asks for.
func compatOptions(s state.State) launcher.Options {
	return launcher.Options{
		OpenGL:          s.Renderer == "opengl",
		NoHardwareVideo: s.NoHardwareVideo,
		SoftwareGL:      s.SoftwareGL,
		ForceX11:        s.ForceX11,
	}
}

// applyLauncher writes or removes the compatibility launcher to match s.
func applyLauncher(real string, s state.State) error {
	if !launcher.Applies() {
		return nil
	}
	want := compatOptions(s)
	if !want.Any() {
		return launcher.Disable()
	}
	return launcher.Enable(real, want)
}

// launchPathFor returns what to hand Sunbird for the saved install: the
// compatibility launcher when any switch is on, otherwise the real artifact.
func launchPathFor(s state.State) string {
	if s.PhoenixPath == "" {
		return ""
	}
	if compatOptions(s).Any() {
		return launcher.LaunchPath(s.PhoenixPath)
	}
	return s.PhoenixPath
}

// resolvePhoenix fills in s.PhoenixPath from state or by discovery.
func resolvePhoenix(opts Options, s *state.State) error {
	if !fileExists(s.PhoenixPath) {
		if p := discoverPhoenix(opts); p != "" {
			s.PhoenixPath = p
		}
	}
	if !fileExists(s.PhoenixPath) {
		return errors.New("could not find the installed Phoenix; pass --appimage <path> to the AppImage")
	}
	return nil
}

// repointSunbird re-runs Sunbird's installer with whatever launchPathFor now
// says, when Sunbird is present.
func repointSunbird(ctx context.Context, opts Options, s *state.State, res *Result) error {
	if _, ok := sunbird.Installed(opts.Platform); !ok {
		return nil
	}
	if err := sunbird.Install(ctx, opts.Platform, launchPathFor(*s)); err != nil {
		return err
	}
	if path, ok := sunbird.Installed(opts.Platform); ok {
		res.SunbirdPath = path
		s.SunbirdPath = path
	}
	return nil
}

// updateCompat applies one compatibility change to an existing install,
// restoring the previous launcher if re-pointing Sunbird fails.
func updateCompat(ctx context.Context, opts Options, option compat.Option, message string, mutate func(*state.State)) (Result, error) {
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	st := compat.For(opts.Platform.OS, option)
	if st.Availability == compat.Unavailable {
		return Result{}, errors.New(st.Note)
	}
	s, _ := state.Load()
	res := Result{PhoenixPath: s.PhoenixPath, PhoenixVersion: s.PhoenixVersion}
	if st.Availability == compat.Automatic {
		fmt.Fprintln(out, st.Note)
		return res, nil
	}
	if err := resolvePhoenix(opts, &s); err != nil {
		return Result{}, err
	}
	res = Result{PhoenixPath: s.PhoenixPath, PhoenixVersion: s.PhoenixVersion}
	prev := s
	mutate(&s)
	if err := applyLauncher(s.PhoenixPath, s); err != nil {
		return Result{}, err
	}
	if err := repointSunbird(ctx, opts, &s, &res); err != nil {
		if rerr := applyLauncher(s.PhoenixPath, prev); rerr != nil {
			return res, fmt.Errorf("%w; could not restore the launcher: %v", err, rerr)
		}
		return res, err
	}
	if err := state.Save(s); err != nil {
		return res, err
	}
	if message != "" {
		fmt.Fprintln(out, message)
	}
	return res, nil
}

// SetOpenGL switches an existing install to (on) or away from the OpenGL
// renderer and re-points Sunbird where the platform supports it.
func SetOpenGL(ctx context.Context, opts Options, on bool) (Result, error) {
	msg := "OpenGL mode off; Phoenix chooses its own renderer."
	if on {
		msg = "OpenGL mode on; Phoenix will not use Vulkan."
	}
	return updateCompat(ctx, opts, compat.OpenGL, msg, func(s *state.State) {
		if on {
			s.Renderer = "opengl"
		} else {
			s.Renderer = ""
		}
	})
}

// SetHardwareVideo turns Phoenix's hardware video acceleration off (fixes
// green camera and screen-share frames) or back on, and re-points Sunbird
// where the platform supports it.
func SetHardwareVideo(ctx context.Context, opts Options, enabled bool) (Result, error) {
	msg := "Hardware video acceleration off; Phoenix will decode video on the CPU."
	if enabled {
		msg = "Hardware video acceleration on."
	}
	return updateCompat(ctx, opts, compat.HardwareVideo, msg, func(s *state.State) {
		s.NoHardwareVideo = !enabled
	})
}

// SetSoftwareGL forces Mesa's llvmpipe renderer (very slow) for GPUs whose
// hardware GL cannot make a surface. Windows does this automatically and
// macOS has no software renderer.
func SetSoftwareGL(ctx context.Context, opts Options, on bool) (Result, error) {
	msg := "Software rendering off."
	if on {
		msg = "Software rendering on; Phoenix will draw on the CPU (very slow)."
	}
	return updateCompat(ctx, opts, compat.SoftwareGL, msg, func(s *state.State) {
		s.SoftwareGL = on
		if on {
			s.ForceX11 = false
		}
	})
}

// SetForceX11 runs Phoenix through XWayland/X11, which lets some old GPUs
// make a hardware GL surface. This applies only where X11 exists.
func SetForceX11(ctx context.Context, opts Options, on bool) (Result, error) {
	msg := "X11 force off."
	if on {
		msg = "X11 force on; Phoenix will use XWayland instead of Wayland."
	}
	return updateCompat(ctx, opts, compat.ForceX11, msg, func(s *state.State) {
		s.ForceX11 = on
		if on {
			s.SoftwareGL = false
		}
	})
}

// Launch starts Phoenix through Sunbird.
func Launch(ctx context.Context, opts Options) error {
	return sunbird.Launch(ctx, opts.Platform)
}

// Uninstall removes what the user asks for.
func Uninstall(ctx context.Context, opts Options, removePhoenix, removeSunbird bool) error {
	s, _ := state.Load()
	if removeSunbird {
		if _, ok := sunbird.Installed(opts.Platform); ok {
			if err := sunbird.Uninstall(ctx, opts.Platform); err != nil {
				return err
			}
		}
	}
	if removePhoenix {
		path := s.PhoenixPath
		if path == "" {
			path = opts.PhoenixDir
		}
		if path != "" {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
			if home, err := os.UserHomeDir(); err == nil {
				wrapper := filepath.Join(home, ".local", "bin", "discord-phoenix")
				if path == wrapper {
					_ = os.RemoveAll(filepath.Join(home, ".local", "share", "discord-phoenix"))
				}
			}
		}
	}
	if removeSunbird {
		s.SunbirdPath = ""
	}
	if removePhoenix {
		_ = launcher.Disable()
		s.PhoenixPath = ""
		s.PhoenixVersion = ""
		s.Source = ""
		s.Renderer = ""
		s.NoHardwareVideo = false
		s.SoftwareGL = false
		s.ForceX11 = false
	}
	return state.Save(s)
}

func choose(ctx context.Context, opts Options) (model.Build, error) {
	if opts.ManualURL != "" {
		return manualBuild(opts)
	}
	candidates, errs := opts.Resolver.Candidates(ctx, opts.Platform)
	if opts.Source != "" && !strings.EqualFold(opts.Source, "auto") {
		filtered := candidates[:0]
		for _, b := range candidates {
			if b.Origin == opts.Source {
				filtered = append(filtered, b)
			}
		}
		candidates = filtered
	}
	if len(candidates) == 0 {
		if len(errs) > 0 {
			return model.Build{}, fmt.Errorf("no usable Phoenix source: %v", errs[0])
		}
		return model.Build{}, errors.New("no usable Phoenix source")
	}
	return candidates[0], nil
}

func manualBuild(opts Options) (model.Build, error) {
	if opts.ManualSHA256 == "" && !opts.Insecure {
		return model.Build{}, errors.New("--url needs --sha256 (or --insecure)")
	}
	kind := model.DistroTar
	lower := strings.ToLower(opts.ManualURL)
	switch {
	case strings.HasSuffix(lower, ".appimage"):
		kind = model.AppImage
	case strings.HasSuffix(lower, ".zip"):
		kind = model.MacZip
	case strings.HasSuffix(lower, ".exe"):
		kind = model.WindowsSetup
	}
	return model.Build{
		OS:     opts.Platform.OS,
		Arch:   opts.Platform.Arch,
		URL:    opts.ManualURL,
		SHA256: opts.ManualSHA256,
		Kind:   kind,
		Origin: "manual",
	}, nil
}

func extension(url string) string {
	for _, ext := range []string{".distro", ".AppImage", ".appimage", ".zip", ".exe"} {
		if strings.HasSuffix(strings.ToLower(url), strings.ToLower(ext)) {
			return ext
		}
	}
	return ".bin"
}
