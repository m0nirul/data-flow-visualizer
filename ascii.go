package main

import (
    "fmt"
    "strings"
)

// ASCIIFlow represents a basic ASCII flow
 type ASCIIFlow struct {
    FlowData []string
}

// NewASCIIFlow creates a new ASCIIFlow instance
func NewASCIIFlow(data []string) *ASCIIFlow {
    return &ASCIIFlow{
        FlowData: data,
    }
}

// Render renders the ASCII flow to the terminal
func (a *ASCIIFlow) Render() {
    for _, line := range a.FlowData {
        fmt.Println(line)
    }
}

// GenerateFlow generates a simple ASCII flow from input data
func (a *ASCIIFlow) GenerateFlow(data []string) {
    a.FlowData = data
    a.Render()
}

// Example usage
func main() {
    data := []string{
        "Start -> Process1 -> Process2 -> End",
        "           |         |         |",
        "           v         v         v",
        "           Data1 -> Data2 -> Data3",
    }
    flow := NewASCIIFlow(data)
    flow.GenerateFlow(data)
}