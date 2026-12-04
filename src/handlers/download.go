package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/salahfarzin/logger"
	"go.uber.org/zap"
)

const logRequestKey = "Request"

func Download(w http.ResponseWriter, r *http.Request) {
	logger.Info(r.RequestURI, zap.String(logRequestKey, r.Method))

	segments := strings.Split(r.URL.Path, "/")
	fileName := fmt.Sprintf("%s-%s", segments[len(segments)-2], segments[len(segments)-1])

	http.ServeFile(w, r, fmt.Sprintf("%s/%s", os.Getenv("TMP_PATH"), fileName))
}
