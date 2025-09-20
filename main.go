package main

import (
    "log"
    "data-flow-visualizer/tracker"
)

func main() {
    tracker := tracker.NewDataFlowTracker()
    tracker.StartTracking()
    log.Println("Real-time data flow tracking started.")
}