package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

// Flow represents the structure of a data flow

type Flow struct {
	Nodes []string `json:"nodes"`
	Edges []Edge   `json:"edges"`
}

// Edge represents a connection between two nodes

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// VisualizeFlow prints the data flow in ASCII art
func VisualizeFlow(flow Flow) {
	for _, node := range flow.Nodes {
		fmt.Println(node)
	}
	for _, edge := range flow.Edges {
		fmt.Printf("%s -> %s\n", edge.From, edge.To)
	}
}

func main() {
	// Load configuration from config.json
	file, err := os.Open("config.json")
	if err != nil {
		log.Fatalf("failed to open config file: %v", err)
	}
	defer file.Close()

	var flow Flow
	if err := json.NewDecoder(file).Decode(&flow); err != nil {
		log.Fatalf("failed to decode config file: %v", err)
	}

	// Visualize the data flow
	VisualizeFlow(flow)
}