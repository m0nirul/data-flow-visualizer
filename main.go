package main

import (
    "data-flow-visualizer/ascii"
)

func main() {
    data := []string{
        "Start -> Process1 -> Process2 -> End",
        "           |         |         |",
        "           v         v         v",
        "           Data1 -> Data2 -> Data3",
    }
    flow := ascii.NewASCIIFlow(data)
    flow.GenerateFlow(data)
}