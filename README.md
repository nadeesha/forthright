# Forthright

A secure Go HTTP server that executes shell commands via a REST API with token-based authentication.

## Features

- POST `/execute` endpoint to run shell commands
- Token-based authentication via `x-forthright-token` header
- Returns stdout and stderr as JSON
- Validates token against `~/.forthright` YAML configuration
- Structured as a reusable Go library

## Installation

### As a binary

```bash
go install github.com/nadeesha/forthright/cmd/forthright@latest
```

### As a library

```bash
go get github.com/nadeesha/forthright
```

## Setup

Create a `~/.forthright` file with your token:
```yaml
token: your-secret-token-here
```

## Usage

### Command Line

Run the server:
```bash
forthright [port]
```

Default port is 9090. Specify a custom port:
```bash
forthright 8080
```

### As a Library

```go
package main

import (
    "log"
    "github.com/nadeesha/forthright"
)

func main() {
    server, err := forthright.NewServer()
    if err != nil {
        log.Fatal(err)
    }

    log.Fatal(server.Start("9090"))
}
```

### API Usage

Execute a command:
```bash
curl -X POST http://localhost:9090/execute \
  -H "Content-Type: application/json" \
  -H "x-forthright-token: your-secret-token-here" \
  -d '{"command": "ls -la"}'
```

Response format:
```json
{
  "stdout": "command output here",
  "stderr": "error output if any",
  "error": "execution error if any"
}
```

## Development

### Testing

```bash
go test -v
```

### Building

```bash
go build ./cmd/forthright
```

## Security

- Requires valid token for all command executions
- Returns 403 Forbidden for invalid/missing tokens
- Executes commands with the permissions of the server process
- Use strong, unique tokens in production environments

## License

MIT License - see [LICENSE](LICENSE) for details.