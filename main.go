package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/run"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/tui"
)

var version = "dev"

// troubleshootingURL is the repo's Q&A, for --faq and the menu.
const troubleshootingURL = "https://github.com/ArthurSimin/phoenix-installer#troubleshooting-qa"

// openTroubleshooting prints the Q&A link and tries to open it.
func openTroubleshooting() {
	fmt.Println("Common problems and fixes: " + troubleshootingURL)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", troubleshootingURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", troubleshootingURL)
	default:
		cmd = exec.Command("xdg-open", troubleshootingURL)
	}
	_ = cmd.Start()
}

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
		noHWVideo      = flag.Bool("no-hw-video", false, "Disable hardware video acceleration, which may fix green camera or screen-share video (Linux)")
		disableHWVideo = flag.Bool("disable-hw-video", false, "Disable hardware video acceleration on an existing install (Linux)")
		enableHWVideo  = flag.Bool("enable-hw-video", false, "Turn hardware video acceleration back on (Linux)")
		softwareRender = flag.Bool("software-render", false, "Force CPU software rendering (Linux; Windows uses WARP automatically)")
		setSoftware    = flag.Bool("set-software-render", false, "Switch an existing install to software rendering (Linux)")
		unsetSoftware  = flag.Bool("unset-software-render", false, "Turn software rendering off (Linux)")
		forceX11       = flag.Bool("force-x11", false, "Use X11/XWayland instead of Wayland (Linux)")
		setForceX11    = flag.Bool("set-force-x11", false, "Switch an existing install to X11 (Linux)")
		unsetForceX11  = flag.Bool("unset-force-x11", false, "Turn the X11 override off (Linux)")
		faq            = flag.Bool("faq", false, "Show the troubleshooting Q&A")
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
		Platform:        platform,
		Resolver:        resolver,
		Source:          *sourceName,
		ManualURL:       *manualURL,
		ManualSHA256:    *manualSHA,
		PhoenixVersion:  *phoenixVersion,
		Insecure:        *insecure,
		PhoenixDir:      *phoenixDir,
		AppImagePath:    *appImage,
		AllowOutdated:   *allowOutdated,
		ForceNewer:      *forceNewer,
		OpenGL:          *openglMode,
		NoHardwareVideo: *noHWVideo,
		SoftwareGL:      *softwareRender,
		ForceX11:        *forceX11,
		Out:             os.Stdout,
	}

	ctx := context.Background()
	switch {
	case *faq:
		openTroubleshooting()
	case *setOpenGL:
		_, err = run.SetOpenGL(ctx, opts, true)
	case *unsetOpenGL:
		_, err = run.SetOpenGL(ctx, opts, false)
	case *disableHWVideo:
		_, err = run.SetHardwareVideo(ctx, opts, false)
	case *enableHWVideo:
		_, err = run.SetHardwareVideo(ctx, opts, true)
	case *setSoftware:
		_, err = run.SetSoftwareGL(ctx, opts, true)
	case *unsetSoftware:
		_, err = run.SetSoftwareGL(ctx, opts, false)
	case *setForceX11:
		_, err = run.SetForceX11(ctx, opts, true)
	case *unsetForceX11:
		_, err = run.SetForceX11(ctx, opts, false)
	case *installAll || *repair:
		_, err = run.InstallAll(ctx, opts)
	case *installPhoenix:
		_, err = run.InstallPhoenix(ctx, opts)
		if err == nil && opts.OpenGL {
			_, err = run.SetOpenGL(ctx, opts, true)
		}
		if err == nil && opts.NoHardwareVideo {
			_, err = run.SetHardwareVideo(ctx, opts, false)
		}
		if err == nil && opts.SoftwareGL {
			_, err = run.SetSoftwareGL(ctx, opts, true)
		}
		if err == nil && opts.ForceX11 {
			_, err = run.SetForceX11(ctx, opts, true)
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
