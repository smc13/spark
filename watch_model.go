package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var outputStyle = func() lipgloss.Style {
	b := lipgloss.RoundedBorder()
	return lipgloss.NewStyle().BorderStyle(b).Padding(0, 1)
}()

type WatchModel struct {
	tasks   []TaskModel
	verbose bool

	keys         keyMap
	help         help.Model
	taskOutput   TaskOutputModel
	height       int
	showOutput   bool
	currentIndex int // Index of the currently selected task
	quitting     bool
}

type keyMap struct {
	Up   key.Binding
	Down key.Binding
	Run  key.Binding
	View key.Binding
	Help key.Binding
	Quit key.Binding
}

// ShortHelp returns keybindings to be shown in the mini help view. It's part
// of the key.Map interface.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Run, k.View, k.Help, k.Quit}
}

// FullHelp returns keybindings for the expanded help view. It's part of the
// key.Map interface.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Run, k.View}, // first column
		{k.Help, k.Quit},              // second column
	}
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "move down"),
	),
	Run: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "run task"),
	),
	View: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "view task output"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "esc", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

func watchModel(tasks []WatchTask, verbose bool) *WatchModel {
	taskModels := make([]TaskModel, len(tasks))
	for i, task := range tasks {
		taskModels[i] = newTaskModel(&task)
	}

	return &WatchModel{
		tasks:   taskModels,
		verbose: verbose,

		keys:       keys,
		help:       help.New(),
		taskOutput: newTaskOutputModel(&tasks[0]),
	}
}

func (m *WatchModel) Init() tea.Cmd {
	// Initialize the model, e.g., set up watchers, etc.
	return nil
}

func (m *WatchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// If we set a width on the help menu it can gracefully truncate
		// its view as needed.
		m.help.Width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Up):
			if m.currentIndex > 0 {
				m.currentIndex--
			} else {
				m.currentIndex = len(m.tasks) - 1 // Wrap around to the last task
			}

			m.taskOutput, _ = m.taskOutput.SetTask(m.tasks[m.currentIndex].task)
		case key.Matches(msg, m.keys.Down):
			if m.currentIndex < len(m.tasks)-1 {
				m.currentIndex++
			} else {
				m.currentIndex = 0 // Wrap around to the first task
			}

			m.taskOutput, _ = m.taskOutput.SetTask(m.tasks[m.currentIndex].task)
		case key.Matches(msg, m.keys.Run):
			cmds = append(cmds, m.tasks[m.currentIndex].runTask())
		case key.Matches(msg, m.keys.View):
			m.showOutput = !m.showOutput
		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		case key.Matches(msg, m.keys.Quit):
			m.quitting = true
			return m, tea.Quit
		}
	}

	for i := range m.tasks {
		var cmd tea.Cmd
		m.tasks[i], cmd = m.tasks[i].Update(msg)
		cmds = append(cmds, cmd)
	}

	var cmd tea.Cmd
	m.taskOutput, cmd = m.taskOutput.Update(msg)

	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *WatchModel) View() string {
	helpView := m.help.View(m.keys)
	tasksView := m.tasksView()

	contentHeight := lipgloss.Height(helpView) + lipgloss.Height(tasksView)
	spacerHeight := m.height - contentHeight - 1
	if spacerHeight < 0 {
		spacerHeight = 0
	}

	left := lipgloss.JoinVertical(lipgloss.Left,
		tasksView,
		strings.Repeat("\n", spacerHeight),
		helpView,
	)

	if !m.showOutput {
		return left
	}

	return lipgloss.JoinHorizontal(lipgloss.Top,
		left,
		outputStyle.Render(m.taskOutput.View()),
	)
}

func (m *WatchModel) tasksView() string {
	padded := lipgloss.NewStyle().Padding(1, 4)

	sections := []string{
		padded.Render(fmt.Sprintf("Spark Watch - %d tasks", len(m.tasks))),
	}

	for i, task := range m.tasks {
		taskView := task.View()
		if i == m.currentIndex {
			taskView = fmt.Sprintf("%s %s", lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5")).Render("›"), taskView)
		} else {
			taskView = fmt.Sprintf("  %s", taskView)
		}

		sections = append(sections, taskView)
	}

	return lipgloss.NewStyle().PaddingLeft(1).PaddingRight(3).Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
}
