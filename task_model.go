package main

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/stopwatch"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type TaskModel struct {
	task *WatchTask

	stopwatch stopwatch.Model
}

type TaskUpdateMsg struct {
}

func newTaskModel(task *WatchTask) TaskModel {
	return TaskModel{
		task: task,

		stopwatch: stopwatch.NewWithInterval(100 * time.Millisecond),
	}
}

func (m TaskModel) Init() tea.Cmd {
	return m.stopwatch.Init()
}

func (m TaskModel) Update(msg tea.Msg) (TaskModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg.(type) {
	case TaskUpdateMsg:
		if m.task.Running() {
			cmds = append(cmds, m.stopwatch.Start())
		} else {
			cmds = append(cmds, m.stopwatch.Stop())
		}
	}

	var cmd tea.Cmd
	m.stopwatch, cmd = m.stopwatch.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m TaskModel) runTask() tea.Cmd {
	if m.task.Running() {
		return nil // Task is already running
	}

	return tea.Sequence(
		m.stopwatch.Reset(),
		func() tea.Msg {
			m.task.Reset()
			return TaskUpdateMsg{}
		},
		func() tea.Msg {
			m.task.Run(context.TODO())
			return TaskUpdateMsg{}
		},
	)
}

func (m TaskModel) View() string {
	var status string
	var style lipgloss.Style

	switch m.task.status {
	case TaskStatusSuccess:
		status = successIcon
		style = successStyle
	case TaskStatusFailure:
		status = failureIcon
		style = failureStyle
	case TaskStatusPending:
		status = pendingIcon
		style = pendingStyle
	}

	var duration string
	if m.task.Running() {
		duration = m.stopwatch.View()
	}

	return fmt.Sprintf(
		"%s %s %s",
		style.Render(status),
		m.task.String(),
		pendingStyle.Render(duration),
	)
}
