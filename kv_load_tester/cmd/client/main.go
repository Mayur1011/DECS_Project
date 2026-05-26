package main

import (
	"fmt"
	"os"

	"github.com/mayur/kv_load_tester/internal/client"
)

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Please provide the client mode (auto or manual)")
		return
	}

	mode := args[1]

	switch mode {
	case "auto":
		fmt.Println("Starting client in automatic mode...")
		client.AutomateRequests()
	case "manual":
		fmt.Println("Starting client in manual mode...")
		client.ManualRequests()
	default:
		fmt.Println("Invalid mode. Please use 'auto' or 'manual'.")
	}
}
