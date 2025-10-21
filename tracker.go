package main

import (
	"fmt"
	"time"
)

type Tracker struct {
	DataFlow map[string][]string
	LastUpdate time.Time
}

func NewTracker() *Tracker {
	return &Tracker{
		DataFlow: make(map[string][]string),
		LastUpdate: time.Now(),
	}
}

func (t *Tracker) UpdateFlow(source, destination string) {
	if _, exists := t.DataFlow[source]; !exists {
		 t.DataFlow[source] = []string{destination}
	} else {
		 t.DataFlow[source] = append(t.DataFlow[source], destination)
	}
	 t.LastUpdate = time.Now()
}

func (t *Tracker) GetFlow() map[string][]string {
	return t.DataFlow
}

func (t *Tracker) PrintFlow() {
	for source, destinations := range t.DataFlow {
		fmt.Printf("Source: %s -> Destinations: %v\n", source, destinations)
	}
}