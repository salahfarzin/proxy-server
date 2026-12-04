package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/salahfarzin/logger"
	"github.com/salahfarzin/proxy-server/src/types"
)

// A downloadPdf reply without a link (an error, or no PDF yet) used to panic
// on the link's type assertion, so the client got no answer at all.
func TestProxyDownloadPdfWithoutLink(t *testing.T) {
	t.Setenv("LOG_PATH", t.TempDir())
	t.Setenv(envTmpPath, t.TempDir())
	logger.Init()

	for name, reply := range map[string]string{
		"error, no return": `{"success":false,"message":"Report not found","return":null}`,
		"return, no link":  `{"success":true,"message":"","return":{"link":null}}`,
	} {
		t.Run(name, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, reply)
			}))
			defer remote.Close()
			t.Setenv("REMOTE_URL", remote.URL)

			rec := httptest.NewRecorder()
			Proxy(rec, httptest.NewRequest(http.MethodGet, "/v1/downloadPdf/195072", nil))

			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want the remote's 404", rec.Code)
			}
			var got types.RemoteResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode reply: %v", err)
			}
			var want types.RemoteResponse
			_ = json.Unmarshal([]byte(reply), &want)
			if got.Message != want.Message || got.Success != want.Success {
				t.Errorf("reply = %+v, want the remote's %+v", got, want)
			}
		})
	}
}
