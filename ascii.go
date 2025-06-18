package main

import (
    "fmt"
    "strings"
)

// RenderASCIIArt renders a simple ASCII art representation of data flow
func RenderASCIIArt(data string) {
    art := "" + data + "\n"
    art += "  /\n /  \\n/----\\n\\----/"
    fmt.Println(art)
}
