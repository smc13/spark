package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TaskOutputModel struct {
	ready    bool
	task     *WatchTask
	viewport viewport.Model
	width    int
}

func newTaskOutputModel(task *WatchTask) TaskOutputModel {
	return TaskOutputModel{
		task:     task,
		ready:    false,
		viewport: viewport.New(0, 0),
	}
}

func (m TaskOutputModel) Init() tea.Cmd {
	return nil
}

func (m TaskOutputModel) headerView() string {
	taskName := m.task.String()
	exitCode := fmt.Sprintf("%d", m.task.exitCode)

	spacer := strings.Repeat(" ", max(0, m.width-lipgloss.Width(taskName)-lipgloss.Width(exitCode)))

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Render(taskName),
		spacer,
		lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Render(exitCode),
	)
}

func (m TaskOutputModel) SetTask(task *WatchTask) (TaskOutputModel, tea.Cmd) {
	m.task = task
	return m, nil
}

func (m TaskOutputModel) Update(msg tea.Msg) (TaskOutputModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		headerHeight := lipgloss.Height(m.headerView())
		verticalMarginHeight := headerHeight
		m.width = msg.Width / 2

		if !m.ready {
			m.viewport = viewport.New(100, msg.Height-verticalMarginHeight)
			m.viewport.Style.BorderLeft(true)
			m.viewport.YPosition = headerHeight
			m.viewport.SetContent(m.task.stdout.String())
			m.ready = true
		} else {
			m.viewport.Width = msg.Width / 2
			m.viewport.Height = msg.Height - verticalMarginHeight
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m TaskOutputModel) View() string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		m.headerView(),
		(m.task.stdout.String()),
	)
}
