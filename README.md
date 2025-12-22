# Data Flow Visualizer

## Description
Visualize data flow in a terminal using ASCII art.

## Features
- ASCII art visualization
- Real-time data flow tracking
- Configurable flow representations

## Installation

```sh
go get -u github.com/yourusername/data-flow-visualizer
```

## Usage

To use the data flow visualizer, you need to configure your data sources and flow representations in the `config.json` file. Here is an example configuration:

```json
{
    "dataSources": [
        {
            "name": "source1",
            "type": "file",
            "path": "/path/to/source1"
        }
    ],
    "flowRepresentations": [
        {
            "name": "flow1",
            "source": "source1",
            "style": "arrows"
        }
    ]
}
```

Run the visualizer with the following command:

```sh
go run main.go
```

## Examples

Here are some examples of how the data flow visualizer can be used:

- **Example 1**: Visualize data flow from a file source.
  - Configuration: `config.json` with a file data source.
  - Command: `go run main.go`

- **Example 2**: Visualize data flow from multiple sources.
  - Configuration: `config.json` with multiple data sources.
  - Command: `go run main.go`

## Contributing
Contributions are welcome! Please open an issue or submit a pull request.

## License
This project is licensed under the MIT License. See the LICENSE file for details.
