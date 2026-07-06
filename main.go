package main

import (
	"fmt"
	"os"

	"tui-pomodoro/config"
	"tui-pomodoro/ui"

	tea "github.com/charmbracelet/bubbletea"
)

const version = "1.0.0"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version":
			fmt.Printf("tui-pomodoro v%s\n", version)
			os.Exit(0)
		case "-h", "--help":
			printHelp()
			os.Exit(0)
		}
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning loading configuration: %v. Using defaults.\n", err)
		cfg = config.DefaultConfig()
	}

	p := tea.NewProgram(ui.NewMainModel(cfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running tui-pomodoro: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("🍅 TUI Pomodoro - Terminal Pomodoro Timer")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  tui-pomodoro           Start the Pomodoro timer app")
	fmt.Println("  tui-pomodoro -v        Display version")
	fmt.Println("  tui-pomodoro -h        Display this help message")
	fmt.Println()
	fmt.Println("In-App Shortcuts:")
	fmt.Println("  Space   - Start / Pause timer")
	fmt.Println("  s       - Manually trigger Short Break")
	fmt.Println("  l       - Manually trigger Long Break")
	fmt.Println("  w       - Manually trigger Focus session")
	fmt.Println("  n       - Skip to next stage")
	fmt.Println("  r       - Reset current stage")
	fmt.Println("  + / -   - Add / Subtract 1 minute")
	fmt.Println("  c       - Open settings menu")
	fmt.Println("  q       - Quit application")
}
