package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	args := os.Args[1:]

	port := uint16(9000)
	var bootstrap string

	for _, arg := range args {
		// Check if it's a port (just a number)
		if p, err := strconv.ParseUint(arg, 10, 16); err == nil {
			port = uint16(p)
		} else {
			bootstrap = arg
		}
	}

	node, err := NewNode(port)
	if err != nil {
		log.Fatalf("failed to start node: %v", err)
	}

	fmt.Printf("Node %04x listening on :%d\n", node.id, port)
	if bootstrap != "" {
		fmt.Printf("Bootstrapping via %s\n", bootstrap)
	}

	node.Run(bootstrap)
}
