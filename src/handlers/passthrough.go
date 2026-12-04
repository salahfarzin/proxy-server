package handlers

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/salahfarzin/logger"
	"go.uber.org/zap"
)

// Passthrough forwards requests to REMOTE_URL and returns the remote's
// answer untouched: status, headers and body byte for byte.
//
// Proxy rewrites replies into the API's {success, return, ...} shape, which
// breaks routes that answer otherwise. /v1/licenses/status, for one, answers
// with a body signed in X-Lock-Signature that the platform verifies byte for
// byte, so it must reach the client exactly as sent.
func Passthrough() http.Handler {
	target, err := url.Parse(os.Getenv("REMOTE_URL"))
	if err != nil {
		panic("REMOTE_URL: " + err.Error())
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
		},
		ModifyResponse: func(res *http.Response) error {
			logger.Info(res.Request.URL.Path,
				zap.String(logResponseKey, http.StatusText(res.StatusCode)),
				zap.Int("StatusCode", res.StatusCode),
			)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.Error("trying to access remote server", err, zap.String("path", r.URL.Path))
			w.WriteHeader(http.StatusBadGateway)
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info(r.URL.Path, zap.String(logRequestKey, r.Method))
		proxy.ServeHTTP(w, r)
	})
}
