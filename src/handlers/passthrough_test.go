package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/salahfarzin/logger"
)

func TestPassthroughKeepsSignedAnswer(t *testing.T) {
	t.Setenv("LOG_PATH", t.TempDir())
	logger.Init()

	// odd spacing and key order: any re-encoding would change these bytes
	const body = `{"status":"active",  "nonce":"0123456789abcdef","expires_at":null}`

	var gotQuery, gotToken string
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotToken = r.Header.Get("X-License-Token")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Lock-Signature", "sig-abc")
		_, _ = io.WriteString(w, body)
	}))
	defer remote.Close()
	t.Setenv("REMOTE_URL", remote.URL)

	req := httptest.NewRequest(http.MethodGet, "/v1/licenses/status?site=a.example&nonce=0123456789abcdef", nil)
	req.Header.Set("X-License-Token", "tok")
	rec := httptest.NewRecorder()

	Passthrough().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %q, want it byte for byte: %q", got, body)
	}
	if got := rec.Header().Get("X-Lock-Signature"); got != "sig-abc" {
		t.Errorf("X-Lock-Signature = %q, want sig-abc", got)
	}
	if gotQuery != "site=a.example&nonce=0123456789abcdef" {
		t.Errorf("remote got query %q", gotQuery)
	}
	if gotToken != "tok" {
		t.Errorf("remote got X-License-Token %q", gotToken)
	}
}

func TestPassthroughRemoteDown(t *testing.T) {
	t.Setenv("LOG_PATH", t.TempDir())
	logger.Init()
	t.Setenv("REMOTE_URL", "http://127.0.0.1:1")

	rec := httptest.NewRecorder()
	Passthrough().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/licenses/status", nil))

	if rec.Code != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", rec.Code)
	}
}
