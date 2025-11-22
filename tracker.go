package main

import (
    "fmt"
    "time"
)

// Tracker struct to manage data flow tracking
type Tracker struct {
    DataFlow map[string][]string
    LastUpdated time.Time
}

// NewTracker initializes a new Tracker
func NewTracker() *Tracker {
    return &Tracker{
        DataFlow: make(map[string][]string),
        LastUpdated: time.Now(),
    }
}

// UpdateDataFlow updates the data flow map
func (t *Tracker) UpdateDataFlow(source string, data string) {
    if _, exists := t.DataFlow[source]; !exists {
        t.DataFlow[source] = []string{}
    }
    t.DataFlow[source] = append(t.DataFlow[source], data)
    t.LastUpdated = time.Now()
}

// PrintDataFlow prints the current data flow map
func (t *Tracker) PrintDataFlow() {
    fmt.Println("Data Flow:")
    for source, data := range t.DataFlow {
        fmt.Printf("%s: %v\n", source, data)
    }
    fmt.Printf("Last Updated: %v\n", t.LastUpdated)
}
