// Package forthright provides a secure HTTP API for executing shell commands
package forthright

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ExecuteRequest represents a command execution request
type ExecuteRequest struct {
	Command string `json:"command"`
}

// ExecuteResponse represents the response from command execution
type ExecuteResponse struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Error  string `json:"error,omitempty"`
}

// ForthrightConfig represents the configuration structure
type ForthrightConfig struct {
	Token string `yaml:"token"`
}

// Server represents the forthright server
type Server struct {
	validToken string
}

// NewServer creates a new forthright server
func NewServer() (*Server, error) {
	s := &Server{}
	if err := s.loadToken(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Server) loadToken() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configPath := filepath.Join(homeDir, ".forthright")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read ~/.forthright: %v", err)
	}

	var config ForthrightConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse ~/.forthright: %v", err)
	}

	if config.Token == "" {
		return fmt.Errorf("token field is empty in ~/.forthright")
	}

	s.validToken = config.Token
	return nil
}

// ExecuteHandler handles the POST /execute endpoint
func (s *Server) ExecuteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	providedToken := r.Header.Get("x-forthright-token")
	if providedToken != s.validToken {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ExecuteResponse{
			Error: "Forbidden: invalid or missing x-forthright-token",
		})
		return
	}

	var req ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ExecuteResponse{
			Error: "Invalid request body",
		})
		return
	}

	cmd := exec.Command("sh", "-c", req.Command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	resp := ExecuteResponse{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		resp.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Start starts the HTTP server on the specified port
func (s *Server) Start(port string) error {
	http.HandleFunc("/execute", s.ExecuteHandler)
	fmt.Printf("Server starting on :%s...\n", port)
	return http.ListenAndServe(":"+port, nil)
}