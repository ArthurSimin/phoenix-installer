package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/run"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/tui"
)

var version = "dev"

func main() {
	var (
		installAll     = flag.Bool("install", false, "Install Phoenix and Sunbird")
		installPhoenix = flag.Bool("install-phoenix", false, "Install or update Phoenix only")
		installSunbird = flag.Bool("install-sunbird", false, "Install or update Sunbird only")
		launch         = flag.Bool("launch", false, "Launch Phoenix through Sunbird")
		repair         = flag.Bool("repair", false, "Repair the existing install")
		uninstall      = flag.Bool("uninstall", false, "Remove Phoenix and Sunbird")
		sourceName     = flag.String("source", "auto", "Source: auto, sunbird-pinned, pin-2498, archive-2498, archive-2.0.2, redeem-mirror")
		manualURL      = flag.String("url", "", "Install from a specific URL")
		manualSHA      = flag.String("sha256", "", "SHA-256 for --url")
		phoenixVersion = flag.String("phoenix-version", "", "Version label for --url (e.g. 0.1.0.2498)")
		insecure       = flag.Bool("insecure", false, "Allow --url without --sha256")
		allowOutdated  = flag.Bool("allow-outdated", false, "Allow a build older than Sunbird supports")
		forceNewer     = flag.Bool("force-newer", false, "Allow a build newer than Sunbird supports")
		openglMode     = flag.Bool("opengl", false, "Use the OpenGL renderer instead of Vulkan (Linux)")
		setOpenGL      = flag.Bool("set-opengl", false, "Switch an existing install to the OpenGL renderer (Linux)")
		unsetOpenGL    = flag.Bool("unset-opengl", false, "Switch an existing install back to the default renderer (Linux)")
		phoenixDir     = flag.String("phoenix-dir", "", "Override the Phoenix install directory")
		appImage       = flag.String("appimage", "", "Override the Linux AppImage path")
		yes            = flag.Bool("yes", false, "Do not ask questions (non-interactive)")
		updateSelf     = flag.Bool("update-self", false, "Update the installer itself")
		showVersion    = flag.Bool("version", false, "Print the version")
	)

	flag.Parse()

	if *showVersion {
		fmt.Printf("phoenix-installer %s\n", version)
		return
	}
	if *updateSelf {
		fmt.Println("Run the one-line install command for your OS to update phoenix-installer.")
		return
	}

	platform, err := model.Detect()
	if err != nil {
		fail(err)
	}

	resolver := source.New()
	if base := os.Getenv("PHOENIX_INSTALLER_BASE"); base != "" {
		resolver.ArchiveBase = base
	}

	opts := run.Options{
		Platform:       platform,
		Resolver:       resolver,
		Source:         *sourceName,
		ManualURL:      *manualURL,
		ManualSHA256:   *manualSHA,
		PhoenixVersion: *phoenixVersion,
		Insecure:       *insecure,
		PhoenixDir:     *phoenixDir,
		AppImagePath:   *appImage,
		AllowOutdated:  *allowOutdated,
		ForceNewer:     *forceNewer,
		OpenGL:         *openglMode,
		Out:            os.Stdout,
	}
	if *openglMode && platform.OS != model.Linux {
		fmt.Fprintln(os.Stderr, "phoenix-installer: OpenGL mode is Linux-only; ignoring --opengl")
		opts.OpenGL = false
	}

	ctx := context.Background()
	switch {
	case *setOpenGL:
		_, err = run.SetOpenGL(ctx, opts, true)
	case *unsetOpenGL:
		_, err = run.SetOpenGL(ctx, opts, false)
	case *installAll || *repair:
		_, err = run.InstallAll(ctx, opts)
	case *installPhoenix:
		_, err = run.InstallPhoenix(ctx, opts)
		if err == nil && opts.OpenGL {
			_, err = run.SetOpenGL(ctx, opts, true)
		}
	case *installSunbird:
		_, err = run.InstallSunbird(ctx, opts)
	case *launch:
		err = run.Launch(ctx, opts)
	case *uninstall:
		err = run.Uninstall(ctx, opts, true, true)
	default:
		err = tui.Run(tui.Options{Run: opts})
	}
	if err != nil {
		fail(err)
	}
	_ = *yes
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "phoenix-installer: %v\n", err)
	os.Exit(1)
}
