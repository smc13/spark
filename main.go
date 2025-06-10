package main

import (
	"context"
	"strings"

	"github.com/alecthomas/kong"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rjeczalik/notify"
)

type CLI struct {
	Verbose   bool     `help:"Enable verbose output." short:"v"`
	Immediate bool     `help:"Run commands immediately on startup." short:"i"`
	Args      []string `arg:"" optional:"" name:"pairs" help:"Pairs of <glob(s)> <command>."`
}

func main() {
	var cli CLI
	kongCtx := kong.Parse(&cli,
		kong.Name("spark"),
		kong.Description("Watch files and run commands on change."),
	)

	var tasks []WatchTask

	if len(cli.Args) <= 1 {
		var configFile string
		if len(cli.Args) == 1 {
			configFile = cli.Args[0]
		}

		// Fallback to config file
		config, file, err := loadConfig(configFile)
		kongCtx.FatalIfErrorf(err, "failed to load configuration file: %s", file)

		tasks = config.Tasks
	} else {
		if len(cli.Args)%2 != 0 {
			kongCtx.Fatalf("You must provide an even number of arguments: <glob> <command>")
		}
		for i := 0; i < len(cli.Args); i += 2 {
			globs := strings.Split(cli.Args[i], ",")
			command := cli.Args[i+1]
			tasks = append(tasks, WatchTask{
				Patterns: globs,
				Command:  command,
			})
		}
	}

	if len(tasks) == 0 {
		kongCtx.Fatalf("No tasks specified. Please provide at least one task.")
	}

	for i := range tasks {
		if err := tasks[i].Prepare(); err != nil {
			kongCtx.Fatalf("Failed to prepare task %s: %v", tasks[i].String(), err)
		}
	}

	kongCtx.FatalIfErrorf(setupNotify(context.Background(), tasks), "failed to set up file watchers")

	if _, err := tea.NewProgram(
		watchModel(tasks, cli.Verbose),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	).Run(); err != nil {
		kongCtx.FatalIfErrorf(err, "failed to start the watch program")
	}
}

func setupNotify(ctx context.Context, tasks []WatchTask) error {
	events := make(chan notify.EventInfo, 1)
	if err := notify.Watch("./...", events, notify.All); err != nil {
		return err
	}

	go watchForUpdates(ctx, events, tasks)
	return nil
}

func watchForUpdates(ctx context.Context, events chan notify.EventInfo, tasks []WatchTask) error {
	defer notify.Stop(events)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case event := <-events:
			for _, task := range tasks {
				if task.Matches(event.Path()) {
					if err := task.Run(ctx); err != nil {
						return err
					}
				}
			}
		}
	}
}
