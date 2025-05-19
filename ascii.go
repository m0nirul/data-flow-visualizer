package main

import (
    "fmt"
    "strings"
)

func RenderASCIIArt(data string) string {
    // Simple ASCII art rendering logic
    lines := strings.Split(data, "\n")
    var result strings.Builder
    for _, line := range lines {
        result.WriteString("|")
        result.WriteString(line)
        result.WriteString("|")
        result.WriteString("\n")
    }
    return result.String()
}
