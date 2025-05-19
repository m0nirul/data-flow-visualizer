package main

import (
    "fmt"
    "os"
    "data-flow-visualizer/ascii"
)

func main() {
    // Example data flow
    data := "Data Flow Visualizer\n-------"
    // Render ASCII art
    asciiArt := ascii.RenderASCIIArt(data)
    // Print to terminal
    fmt.Println(asciiArt)
}
