// Package forthright provides a secure HTTP API for executing shell commands with token-based authentication.
//
// The package reads authentication tokens from ~/.forthright YAML configuration file and exposes
// a REST endpoint that allows authenticated clients to execute shell commands remotely.
//
// Example usage:
//
//	server, err := forthright.NewServer()
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	err = server.Start("9090")
//	if err != nil {
//		log.Fatal(err)
//	}
//
// The server requires a ~/.forthright configuration file in YAML format:
//
//	token: your-secret-token-here
//
// Security considerations:
//   - Commands are executed with the same privileges as the server process
//   - All requests must include a valid x-forthright-token header
//   - Invalid tokens return HTTP 403 Forbidden
//   - Command output includes both stdout and stderr
package forthright