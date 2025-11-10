package main

import (
	"bytes"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCallNewKeyEndpoint(t *testing.T) {
	tests := []struct {
		name        string
		setupServer func() *httptest.Server
		client      *http.Client
		baseURL     string
		email       string
		wantError   string
		wantLog     string
		wantKey     string
	}{
		{
			name: "success 200",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("expected POST, got %s", r.Method)
					}
					if r.URL.Path != "/api-key" {
						t.Errorf("expected /api-key, got %s", r.URL.Path)
					}
					body, _ := io.ReadAll(r.Body)
					if string(body) != `{"email":"test@example.com"}` {
						t.Errorf("unexpected body: %s", body)
					}
					_, err := w.Write([]byte(`{"apiKeyValue":"1234"}`))
					if err != nil {
						t.Fatal(err)
					}
					w.WriteHeader(http.StatusOK)
				}))
			},
			email:   "test@example.com",
			wantKey: "1234",
		},
		{
			name: "non-success 400 bad request",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Error(w, "bad request", http.StatusBadRequest)
				}))
			},
			email:     "bad@example.com",
			wantError: "non-success response status 400",
			wantLog:   "failed to request new key",
		},
		{
			name:        "invalid URL error",
			setupServer: func() *httptest.Server { return nil },
			baseURL:     ":",
			email:       "user@example.com",
			wantError:   "failed to create request",
		},
		{
			name: "network failure",
			setupServer: func() *httptest.Server {
				// intentionally closed listener to simulate connection failure
				ln, _ := net.Listen("tcp", "127.0.0.1:0")
				addr := ln.Addr().String()
				ln.Close()
				return &httptest.Server{URL: "http://" + addr}
			},
			email:     "user@example.com",
			wantError: "failed to send request",
			client:    &http.Client{Timeout: time.Second},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *httptest.Server
			if tt.setupServer != nil {
				server = tt.setupServer()
			}
			if server != nil && server.Listener != nil {
				defer server.Close()
				if tt.baseURL == "" {
					tt.baseURL = server.URL
				}
			}

			var buf bytes.Buffer
			log.SetOutput(&buf)
			defer log.SetOutput(io.Discard)

			ma := MA{
				state: State{
					apiURL: tt.baseURL,
					email:  tt.email,
					client: tt.client,
				},
			}
			keyValue, err := ma.callNewKeyEndpoint()

			if tt.wantLog != "" && !strings.Contains(buf.String(), tt.wantLog) {
				t.Errorf("expected log to contain %q, got logs:\n%s", tt.wantLog, buf.String())
			}

			if tt.wantError != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantError)
				}
				if !strings.Contains(err.Error(), tt.wantError) {
					t.Errorf("expected error to contain %q, got %q", tt.wantError, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if keyValue != tt.wantKey {
				t.Errorf("wrong keyValue, got %q, wanted %q", keyValue, tt.wantKey)
			}
		})
	}
}
