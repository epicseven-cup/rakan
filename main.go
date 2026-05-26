package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	types "github.com/epicseven-cup/rakan/model"
	"github.com/epicseven-cup/rakan/tui"
)

var version = "0.1.0"

func main() {
	var (
		urlFlag     = flag.String("url", "", "Pre-fill the URL field")
		bodyFlag    = flag.String("body", "", "Pre-fill the body field")
		methodFlag  = flag.String("method", "", "Pre-select HTTP method")
		envFlag     = flag.String("env", "", "Activate named environment")
		colFlag     = flag.String("collection", "", "Open to named collection")
		versionFlag = flag.Bool("version", false, "Print version and exit")
	)
	flag.Parse()

	if *versionFlag {
		fmt.Println("rakan", version)
		os.Exit(0)
	}

	opts := types.StartupOpts{
		URL:            *urlFlag,
		Body:           *bodyFlag,
		EnvName:        *envFlag,
		CollectionName: *colFlag,
	}
	if *methodFlag != "" {
		opts.Method = types.HTTPMethod(*methodFlag)
	}

	m, err := tui.New(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
