package main

import (
	"bytes"
	"context"
	"errors"
	"os/exec"

	"github.com/gobwas/glob"
	"github.com/kballard/go-shellquote"
)

type TaskStatus int

const (
	TaskStatusSuccess TaskStatus = iota
	TaskStatusFailure
	TaskStatusPending
)

type WatchTask struct {
	Name     string   `yaml:"name" toml:"name"`         // Name of the task, used for display purposes
	Patterns []string `yaml:"match" toml:"match"`       // Glob patterns to match files
	Command  string   `yaml:"command" toml:"command"`   // Command to run when a file change is detected
	When     string   `yaml:"when" toml:"when"`         // Evaluation that returns true or false to determine if the task should run
	Debounce int      `yaml:"debounce" toml:"debounce"` // Debounce time in milliseconds to avoid running the task too frequently
	BaseDir  string   `yaml:"base" toml:"base"`         // Base directory for the task, used to resolve relative paths

	cmd      []string `yaml:"-" toml:"-"` // Cached command to run, built by parsing the Command field using shellquote
	globs    []glob.Glob
	status   TaskStatus   `yaml:"-" toml:"-"`
	exitCode int          `yaml:"-" toml:"-"`
	stdout   bytes.Buffer `yaml:"-" toml:"-"`
	stderr   bytes.Buffer `yaml:"-" toml:"-"`
}

// String return a string representation of the WatchTask.
// If the task has a name, it returns that; otherwise, it returns the first pattern.
func (t *WatchTask) String() string {
	if t.Name != "" {
		return t.Name
	}
	if len(t.Patterns) > 0 {
		return t.Patterns[0]
	}

	return "Invalid task"
}

func (t *WatchTask) Prepare() error {
	if len(t.Patterns) == 0 {
		return errors.New("no patterns specified for the task")
	}

	if t.Command == "" {
		return errors.New("no command specified for the task")
	}

	parts, err := shellquote.Split(t.Command)
	if err != nil {
		return err
	}

	t.cmd = parts

	for _, pattern := range t.Patterns {
		g, err := glob.Compile(pattern)
		if err != nil {
			return err // Invalid glob pattern
		}
		t.globs = append(t.globs, g)
	}

	return nil
}

func (t *WatchTask) Matches(file string) bool {
	if len(t.globs) == 0 {
		for _, pattern := range t.Patterns {
			g, err := glob.Compile(pattern)
			if err != nil {
				return false // Invalid glob pattern
			}
			t.globs = append(t.globs, g)
		}
	}

	for _, g := range t.globs {
		if g.Match(file) {
			return true
		}
	}

	return false
}

func (t *WatchTask) Run(ctx context.Context) error {
	cmd, err := t.buildCommand()
	if err != nil {
		// set the stderr to the error message
		t.stdout.WriteString(err.Error())
		return err
	}

	err = cmd.Run()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			t.exitCode = exitError.ExitCode()
			t.status = TaskStatusFailure
		} else {
			return err
		}
	} else {
		t.exitCode = 0
		t.status = TaskStatusSuccess
	}

	return nil
}

func (t *WatchTask) Reset() {
	t.status = TaskStatusPending
	t.exitCode = 0
	t.stdout.Reset()
	t.stderr.Reset()
}

func (t *WatchTask) Running() bool {
	return t.status == TaskStatusPending
}

func (t *WatchTask) buildCommand() (*exec.Cmd, error) {
	cmd := exec.Command(t.cmd[0], t.cmd[1:]...) // Use the first part as the command and the rest as arguments
	cmd.Dir = t.BaseDir
	cmd.Stdout = &t.stdout
	cmd.Stderr = &t.stderr

	return cmd, nil
}
