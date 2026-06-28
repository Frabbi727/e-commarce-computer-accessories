package main

import (
	"log"
	"os"
	"os/exec"
)

func main() {
	// Delegate execution to the modular monolith API entry point
	cmd := exec.Command("go", "run", "./backend/cmd/api/main.go")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		log.Fatalf("Error running modular API server: %v", err)
	}
}
