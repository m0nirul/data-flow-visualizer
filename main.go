package main

import (
    "encoding/json"
    "fmt"
    "io/ioutil"
    "time"
)

var config Config

type Config struct {
    FlowRepresentation string `json:"flow_representation"`
}

func loadConfig() {
    file, _ := ioutil.ReadFile("config.json")
    _ = json.Unmarshal(file, &config)
}

func main() {
    loadConfig()
    for {
        // Simulate real-time data flow
        data := "Data Flow"
        RenderASCIIArt(data)
        time.Sleep(2 * time.Second)
    }
}
