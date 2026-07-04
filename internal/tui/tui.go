package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type view int

const (
	viewMenu view = iota
	viewBusy
	viewOutput
	viewAuth
)

type action int

const (
	actIndex action = iota
	actImpact
	actTests
	actDoctor
	actReport
	actAuth
)

type menuItem struct {
	title string
	desc  string
	act   action
}

const (
	headerLines = 3
	footerLines = 3
)

type Model struct {
	backend   Backend
	state     view
	items     []menuItem
	cursor    int
	spinner   spinner.Model
	viewport  viewport.Model
	busyLabel string
	title     string
	providers []ProviderStatus
	width     int
	height    int
	ready     bool
}

func NewModel(backend Backend) Model {
	sp := spinner.New(spinner.WithSpinner(spinner.Dot))
	sp.Style = cursorStyle
	return Model{
		backend: backend,
		state:   viewMenu,
		spinner: sp,
		items: []menuItem{
			{"Index", "Build the dependency graph", actIndex},
			{"Impact", "Analyze the git working tree vs HEAD", actImpact},
			{"Tests", "Suggest tests for the current changes", actTests},
			{"Doctor", "Unresolved imports and runtime hints", actDoctor},
			{"Report", "Generate an AI impact report", actReport},
			{"Auth", "Manage Claude / Codex subscriptions", actAuth},
		},
	}
}

func Run(backend Backend) error {
	_, err := tea.NewProgram(NewModel(backend), tea.WithAltScreen()).Run()
	return err
}

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		h := msg.Height - headerLines - footerLines
		if h < 3 {
			h = 3
		}
		w := msg.Width - 4
		if w < 10 {
			w = 10
		}
		if !m.ready {
			m.viewport = viewport.New(w, h)
			m.ready = true
		} else {
			m.viewport.Width = w
			m.viewport.Height = h
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case indexDoneMsg:
		return m.showOutput("Index", formatIndex(msg.stats, msg.err)), nil
	case impactDoneMsg:
		return m.showOutput("Impact", formatImpact(msg.res, msg.err)), nil
	case testsDoneMsg:
		return m.showOutput("Tests", formatTests(msg.res, msg.err)), nil
	case doctorDoneMsg:
		return m.showOutput("Doctor", formatDoctor(msg.text, msg.err)), nil
	case reportDoneMsg:
		return m.showOutput("Report", formatReport(msg.path, msg.err)), nil
	case loginDoneMsg:
		m.providers = m.backend.AuthStatus()
		m.state = viewAuth
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch m.state {
	case viewMenu:
		return m.handleMenuKey(msg)
	case viewOutput:
		return m.handleOutputKey(msg)
	case viewAuth:
		return m.handleAuthKey(msg)
	case viewBusy:
		return m, nil
	}
	return m, nil
}

func (m Model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.items)-1 {
			m.cursor++
		}
	case "enter", " ":
		return m.selectAction()
	}
	return m, nil
}

func (m Model) selectAction() (tea.Model, tea.Cmd) {
	item := m.items[m.cursor]
	switch item.act {
	case actIndex:
		m.state = viewBusy
		m.busyLabel = "Building dependency graph"
		return m, runIndex(m.backend)
	case actImpact:
		m.state = viewBusy
		m.busyLabel = "Computing impact"
		return m, runImpact(m.backend)
	case actTests:
		m.state = viewBusy
		m.busyLabel = "Selecting tests"
		return m, runTests(m.backend)
	case actDoctor:
		m.state = viewBusy
		m.busyLabel = "Scanning for unresolved imports"
		return m, runDoctor(m.backend)
	case actReport:
		m.state = viewBusy
		m.busyLabel = "Generating AI report (this may take a while)"
		return m, runReport(m.backend)
	case actAuth:
		m.providers = m.backend.AuthStatus()
		m.state = viewAuth
		return m, nil
	}
	return m, nil
}

func (m Model) handleOutputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		m.state = viewMenu
		return m, nil
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Model) handleAuthKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "backspace":
		m.state = viewMenu
		return m, nil
	case "c":
		return m, runLogin(m.backend, "claude")
	case "x":
		return m, runLogin(m.backend, "codex")
	case "r":
		m.providers = m.backend.AuthStatus()
		return m, nil
	}
	return m, nil
}

func (m Model) showOutput(title, body string) Model {
	m.title = title
	m.state = viewOutput
	if m.ready {
		m.viewport.SetContent(body)
		m.viewport.GotoTop()
	}
	return m
}

func (m Model) View() string {
	if !m.ready {
		return "\n  starting domino..."
	}
	switch m.state {
	case viewBusy:
		return m.renderFrame(m.spinner.View()+" "+m.busyLabel, m.helpLine("ctrl+c quit"))
	case viewOutput:
		return m.renderFrame(m.viewport.View(), m.helpLine("↑/↓ scroll · esc back · ctrl+c quit"))
	case viewAuth:
		return m.renderFrame(m.renderAuth(), m.helpLine("c login claude · x login codex · r refresh · esc back"))
	default:
		return m.renderFrame(m.renderMenu(), m.helpLine("↑/↓ move · enter select · q quit"))
	}
}

func (m Model) renderFrame(body, footer string) string {
	header := titleStyle.Render(" domino ") + "  " + subtitleStyle.Render(m.headerSubtitle())
	return appStyle.Render(header + "\n\n" + body + "\n\n" + footer)
}

func (m Model) headerSubtitle() string {
	switch m.state {
	case viewOutput:
		return m.title
	case viewAuth:
		return "subscriptions"
	case viewBusy:
		return "working"
	default:
		return "dependency impact analysis"
	}
}

func (m Model) helpLine(text string) string {
	return helpStyle.Render(text)
}

func (m Model) renderMenu() string {
	var b strings.Builder
	if m.width >= logoMinWidth {
		b.WriteString(renderLogo() + "\n\n")
	}
	for i, item := range m.items {
		cursor := "  "
		title := itemStyle.Render(item.title)
		if i == m.cursor {
			cursor = cursorStyle.Render("▸ ")
			title = selectedItemStyle.Render(item.title)
		}
		b.WriteString(fmt.Sprintf("%s%s\n    %s\n", cursor, title, itemDescStyle.Render(item.desc)))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) renderAuth() string {
	var b strings.Builder
	for _, p := range m.providers {
		badge := badBadge.Render("not linked")
		if p.Linked {
			badge = okBadge.Render("linked")
		}
		b.WriteString(fmt.Sprintf("  %-8s %s\n", p.Name, badge))
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatIndex(stats GraphStats, err error) string {
	if err != nil {
		return renderErr(err)
	}
	return fmt.Sprintf("%s\n\nnodes: %d\nedges: %d", outputTitleStyle.Render("Dependency graph"), stats.Nodes, stats.Edges)
}

func formatImpact(res ImpactResult, err error) string {
	if err != nil {
		return renderErr(err)
	}
	var b strings.Builder
	b.WriteString(outputTitleStyle.Render("Changed files") + "\n")
	if len(res.Origins) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, o := range res.Origins {
		b.WriteString("  " + o + "\n")
	}
	b.WriteString("\n" + outputTitleStyle.Render("Affected downstream") + "\n")
	if len(res.Rows) == 0 {
		b.WriteString("  (no downstream impact)\n")
	}
	for _, r := range res.Rows {
		b.WriteString(fmt.Sprintf("  %s  depth=%d score=%.4f\n", r.Path, r.Depth, r.Score))
	}
	if len(res.Critical) > 0 {
		b.WriteString("\n" + outputTitleStyle.Render("Critical fan-in touched") + "\n")
		for _, c := range res.Critical {
			b.WriteString("  " + badBadge.Render(c) + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatTests(res TestResult, err error) string {
	if err != nil {
		return renderErr(err)
	}
	var b strings.Builder
	b.WriteString(outputTitleStyle.Render("Suggested tests") + "\n")
	if len(res.Paths) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, p := range res.Paths {
		b.WriteString("  " + p + "\n")
	}
	b.WriteString("\n" + subtitleStyle.Render("command: ") + res.Command)
	return b.String()
}

func formatDoctor(text string, err error) string {
	if err != nil {
		return renderErr(err)
	}
	if strings.TrimSpace(text) == "" {
		return "  no issues found"
	}
	return text
}

func formatReport(path string, err error) string {
	if err != nil {
		return renderErr(err)
	}
	return okBadge.Render("report written") + "\n\n" + path
}

func renderErr(err error) string {
	return errStyle.Render("error") + "\n\n" + lipgloss.NewStyle().Foreground(colorFg).Render(err.Error())
}
