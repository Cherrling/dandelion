package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	port := flag.Int("port", 9000, "listen port")
	bootstrap := flag.String("bootstrap", "", "bootstrap peer address (host:port)")
	flag.Parse()

	node, err := NewNode(uint16(*port), nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start node: %v\n", err)
		os.Exit(1)
	}

	node.Start(*bootstrap)
	defer node.Stop()

	p := tea.NewProgram(newModel(node))

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
