package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
)

type indexDoneMsg struct {
	stats GraphStats
	err   error
}

type impactDoneMsg struct {
	res ImpactResult
	err error
}

type testsDoneMsg struct {
	res TestResult
	err error
}

type doctorDoneMsg struct {
	text string
	err  error
}

type reportDoneMsg struct {
	path string
	err  error
}

type loginDoneMsg struct {
	err error
}

func runIndex(b Backend) tea.Cmd {
	return func() tea.Msg {
		stats, err := b.Index(context.Background())
		return indexDoneMsg{stats: stats, err: err}
	}
}

func runImpact(b Backend) tea.Cmd {
	return func() tea.Msg {
		res, err := b.Impact(context.Background())
		return impactDoneMsg{res: res, err: err}
	}
}

func runTests(b Backend) tea.Cmd {
	return func() tea.Msg {
		res, err := b.Tests(context.Background())
		return testsDoneMsg{res: res, err: err}
	}
}

func runDoctor(b Backend) tea.Cmd {
	return func() tea.Msg {
		text, err := b.Doctor(context.Background())
		return doctorDoneMsg{text: text, err: err}
	}
}

func runReport(b Backend) tea.Cmd {
	return func() tea.Msg {
		path, err := b.GenerateReport(context.Background(), "")
		return reportDoneMsg{path: path, err: err}
	}
}

func runLogin(b Backend, provider string) tea.Cmd {
	return tea.ExecProcess(b.LoginCmd(provider), func(err error) tea.Msg {
		return loginDoneMsg{err: err}
	})
}
