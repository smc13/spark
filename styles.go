package main

import "github.com/charmbracelet/lipgloss"

const successIcon = "✓"
const failureIcon = "✗"
const pendingIcon = "~"

var mutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("0"))
var successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
var failureStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
var pendingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
