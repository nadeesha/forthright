package forthright

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewServer(t *testing.T) {
	homeDir, _ := os.UserHomeDir()
	testConfig := filepath.Join(homeDir, ".forthright")

	originalContent, err := os.ReadFile(testConfig)
	if err == nil {
		defer os.WriteFile(testConfig, originalContent, 0644)
	}

	os.WriteFile(testConfig, []byte("token: test-token-123"), 0644)

	server, err := NewServer()
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	if server.validToken != "test-token-123" {
		t.Errorf("Expected token 'test-token-123', got '%s'", server.validToken)
	}
}

func TestExecuteHandler(t *testing.T) {
	server := &Server{validToken: "test-token"}

	tests := []struct {
		name       string
		token      string
		command    string
		wantStatus int
		wantError  bool
	}{
		{
			name:       "valid token with echo",
			token:      "test-token",
			command:    "echo hello",
			wantStatus: http.StatusOK,
			wantError:  false,
		},
		{
			name:       "missing token",
			token:      "",
			command:    "echo hello",
			wantStatus: http.StatusForbidden,
			wantError:  true,
		},
		{
			name:       "invalid token",
			token:      "wrong-token",
			command:    "echo hello",
			wantStatus: http.StatusForbidden,
			wantError:  true,
		},
		{
			name:       "command with error",
			token:      "test-token",
			command:    "ls /nonexistent",
			wantStatus: http.StatusOK,
			wantError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody, _ := json.Marshal(ExecuteRequest{Command: tt.command})
			req := httptest.NewRequest("POST", "/execute", bytes.NewBuffer(reqBody))
			if tt.token != "" {
				req.Header.Set("x-forthright-token", tt.token)
			}
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			server.ExecuteHandler(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}

			var resp ExecuteResponse
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.wantError && resp.Error == "" {
				t.Error("Expected error in response, got none")
			}

			if !tt.wantError && tt.wantStatus == http.StatusOK && resp.Error == "" && resp.Stdout == "" {
				t.Error("Expected stdout output, got none")
			}
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	server := &Server{validToken: "test-token"}
	req := httptest.NewRequest("GET", "/execute", nil)
	w := httptest.NewRecorder()

	server.ExecuteHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestInvalidJSON(t *testing.T) {
	server := &Server{validToken: "test-token"}

	req := httptest.NewRequest("POST", "/execute", bytes.NewBufferString("invalid json"))
	req.Header.Set("x-forthright-token", "test-token")
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	server.ExecuteHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp ExecuteResponse
	json.NewDecoder(w.Body).Decode(&resp)

	if resp.Error != "Invalid request body" {
		t.Errorf("Expected 'Invalid request body' error, got '%s'", resp.Error)
	}
}