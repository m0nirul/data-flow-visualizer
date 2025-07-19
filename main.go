package main

import (
    "log"
    "data-flow-visualizer/tracker"
)

func main() {
    t := tracker.NewTracker()
    t.StartTracking()
    log.Println("Real-time data flow tracking started")
}