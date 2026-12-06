// Package tui is the Equilotl-style terminal interface.
package tui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/run"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

// Choice is a menu action.
type Choice int

const (
	InstallAll Choice = iota
	InstallPhoenix
	InstallSunbird
	Launch
	Repair
	Uninstall
	ToggleOpenGL
	ToggleHWVideo
	FAQ
	Help
	Quit
)

func menuChoices(os model.OS) []Choice {
	items := []Choice{InstallAll, InstallPhoenix, InstallSunbird, Launch, Repair, Uninstall}
	if os == model.Linux {
		items = append(items, ToggleOpenGL, ToggleHWVideo)
	}
	return append(items, FAQ, Help, Quit)
}

func choiceLabel(c Choice) string {
	switch c {
	case InstallAll:
		return "Install Phoenix + Sunbird (recommended)"
	case InstallPhoenix:
		return "Install / Update Phoenix only"
	case InstallSunbird:
		return "Install / Update Sunbird only"
	case Launch:
		return "Launch Phoenix through Sunbird"
	case Repair:
		return "Repair"
	case Uninstall:
		return "Uninstall"
	case ToggleOpenGL:
		return "Use OpenGL renderer (Linux, no Vulkan)"
	case ToggleHWVideo:
		return "Turn hardware video acceleration off (fixes green video)"
	case FAQ:
		return "Common problems (Q&A)"
	case Help:
		return "View Help"
	case Quit:
		return "Quit"
	}
	return ""
}

const warning = "If you're not a Discord employee you WILL need Sunbird to make it launch and work correctly."

const troubleshootingURL = "https://github.com/ArthurSimin/phoenix-installer#troubleshooting-qa"

// Options is everything the UI needs.
type Options struct {
	Run run.Options
}

type screen int

const (
	screenMenu screen = iota
	screenRunning
	screenDone
	screenError
	screenHelp
	screenFAQ
	screenConfirm
)

// Model is the Bubble Tea state.
type Model struct {
	opts      Options
	cursor    int
	choice    Choice
	screen    screen
	message   string
	err       error
	status    string
	renderer  string
	noHWVideo bool
}

type doneMsg struct {
	result run.Result
	err    error
}

var (
	cyan  = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	faint = lipgloss.NewStyle().Faint(true)
	red   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	green = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	bold  = lipgloss.NewStyle().Bold(true)
)

// NewModel builds the first screen.
func NewModel(opts Options) Model {
	status := "Phoenix: not installed"
	renderer := ""
	noHWVideo := false
	if s, err := state.Load(); err == nil {
		renderer = s.Renderer
		noHWVideo = s.NoHardwareVideo
		if s.PhoenixPath != "" {
			status = "Phoenix: installed"
			if s.PhoenixVersion != "" {
				status = "Phoenix " + s.PhoenixVersion
			}
			if s.SunbirdPath != "" {
				status += "  •  Sunbird ready"
			}
			if s.Renderer == "opengl" {
				status += "  •  OpenGL"
			}
			if s.NoHardwareVideo {
				status += "  •  software video"
			}
		}
	}
	if opts.Run.Resolver == nil {
		opts.Run.Resolver = source.New()
	}
	return Model{opts: opts, status: status, renderer: renderer, noHWVideo: noHWVideo}
}

func (m Model) menu() []Choice { return menuChoices(m.opts.Run.Platform.OS) }

func (m Model) menuLabel(c Choice) string {
	if c == ToggleOpenGL && m.renderer == "opengl" {
		return "Use default renderer (Linux)"
	}
	if c == ToggleHWVideo && m.noHWVideo {
		return "Turn hardware video acceleration on"
	}
	return choiceLabel(c)
}

// Run starts the interactive program.
func Run(opts Options) error {
	_, err := tea.NewProgram(NewModel(opts), tea.WithAltScreen()).Run()
	return err
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.screen = screenDone
		if s, err := state.Load(); err == nil {
			m.renderer = s.Renderer
			m.noHWVideo = s.NoHardwareVideo
			// Keep the options a later Repair/Sunbird install copies in sync
			// with what the user just chose.
			m.opts.Run.OpenGL = s.Renderer == "opengl"
			m.opts.Run.NoHardwareVideo = s.NoHardwareVideo
		}
		if msg.err != nil {
			m.screen = screenError
			m.err = msg.err
			return m, nil
		}
		m.message = fmt.Sprintf("Done: Phoenix %s at %s", msg.result.PhoenixVersion, msg.result.PhoenixPath)
		if msg.result.SunbirdPath != "" {
			m.message += "\nSunbird: " + msg.result.SunbirdPath
		}
		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case screenMenu:
			menu := m.menu()
			if m.cursor >= len(menu) {
				m.cursor = len(menu) - 1
			}
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(menu)-1 {
					m.cursor++
				}
			case "enter":
				m.choice = menu[m.cursor]
				if m.choice == Quit {
					return m, tea.Quit
				}
				if m.choice == Help {
					m.screen = screenHelp
					return m, nil
				}
				if m.choice == FAQ {
					m.screen = screenFAQ
					return m, nil
				}
				if m.choice == Uninstall {
					m.screen = screenConfirm
					return m, nil
				}
				m.screen = screenRunning
				return m, m.action()
			}
		case screenConfirm:
			switch msg.String() {
			case "y", "Y", "enter":
				m.screen = screenRunning
				return m, m.action()
			case "n", "N", "esc", "q":
				m.screen = screenMenu
			case "ctrl+c":
				return m, tea.Quit
			}
		case screenHelp, screenFAQ, screenDone, screenError:
			switch msg.String() {
			case "enter", "esc", "q":
				m.screen = screenMenu
				m.err = nil
				m.message = ""
			case "ctrl+c":
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m Model) action() tea.Cmd {
	choice := m.choice
	opts := m.opts.Run
	return func() tea.Msg {
		ctx := context.Background()
		switch choice {
		case InstallAll, Repair:
			res, err := run.InstallAll(ctx, opts)
			return doneMsg{result: res, err: err}
		case InstallPhoenix:
			res, err := run.InstallPhoenix(ctx, opts)
			return doneMsg{result: res, err: err}
		case InstallSunbird:
			res, err := run.InstallSunbird(ctx, opts)
			return doneMsg{result: res, err: err}
		case Launch:
			return doneMsg{err: run.Launch(ctx, opts)}
		case Uninstall:
			return doneMsg{err: run.Uninstall(ctx, opts, true, true)}
		case ToggleOpenGL:
			s, _ := state.Load()
			res, err := run.SetOpenGL(ctx, opts, s.Renderer != "opengl")
			return doneMsg{result: res, err: err}
		case ToggleHWVideo:
			s, _ := state.Load()
			res, err := run.SetHardwareVideo(ctx, opts, s.NoHardwareVideo)
			return doneMsg{result: res, err: err}
		}
		return doneMsg{}
	}
}

// View implements tea.Model.
func (m Model) View() string {
	var b strings.Builder
	b.WriteString(red.Render("! "+warning) + "\n")
	b.WriteString(faint.Render("Unofficial. Not affiliated with Discord.  •  "+m.status) + "\n\n")

	switch m.screen {
	case screenFAQ:
		b.WriteString(bold.Render("Common problems (Q&A)") + "\n\n")
		b.WriteString("Gate says \"This app isn't available for your account\":\n")
		b.WriteString("launch Sunbird, not Phoenix, from your app menu.\n\n")
		if m.opts.Run.Platform.OS == model.Linux {
			b.WriteString("Green camera or screen-share video:\n")
			b.WriteString("use \"Turn hardware video acceleration off\" above.\n\n")
			b.WriteString("No Vulkan / crashes on an old GPU:\n")
			b.WriteString("use \"Use OpenGL renderer\" above.\n\n")
		} else {
			b.WriteString("The OpenGL and hardware-video workarounds are Linux-only.\n\n")
		}
		b.WriteString("Full Q&A: " + troubleshootingURL + "\n\n")
		b.WriteString(faint.Render("Press Enter to go back.") + "\n")
	case screenHelp:
		b.WriteString(bold.Render("Help") + "\n\n")
		b.WriteString("This installer fetches the build Sunbird supports, verifies it,\n")
		b.WriteString("installs Phoenix, then runs Sunbird's official installer.\n\n")
		b.WriteString("Sources, best first: Sunbird's pinned manifest, the embedded 2498\n")
		b.WriteString("pin, this repo's archive, then the redeem mirror.\n\n")
		b.WriteString(faint.Render("Press Enter to go back.") + "\n")
	case screenConfirm:
		b.WriteString(red.Render("This removes Phoenix and Sunbird, not your Discord data.") + "\n\n")
		b.WriteString("Remove both? " + bold.Render("[y/N]") + "\n")
	case screenRunning:
		b.WriteString(cyan.Render("Working...") + "\n")
		b.WriteString(faint.Render("Downloads can take a few minutes.") + "\n")
	case screenDone:
		b.WriteString(green.Render(m.message) + "\n\n")
		b.WriteString(faint.Render("Press Enter to go back.") + "\n")
	case screenError:
		b.WriteString(red.Render("Failed: "+m.err.Error()) + "\n\n")
		b.WriteString(faint.Render("Press Enter to go back.") + "\n")
	default:
		b.WriteString(faint.Render("Use arrow keys to navigate, Enter to confirm") + "\n")
		b.WriteString(cyan.Render("?") + " " + bold.Render("What would you like to do?") + "\n")
		for i, choice := range m.menu() {
			label := m.menuLabel(choice)
			if i == m.cursor {
				b.WriteString("  " + cyan.Render("▸") + " " + bold.Render(label) + "\n")
			} else {
				b.WriteString("    " + label + "\n")
			}
		}
	}
	return b.String()
}
