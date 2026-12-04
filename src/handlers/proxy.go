package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/salahfarzin/logger"
	"github.com/salahfarzin/proxy-server/src/types"
	"github.com/salahfarzin/proxy-server/src/utils"
	"go.uber.org/zap"
)

const (
	logResponseKey    = "Response"
	contentType       = "application/json"
	headerContentType = "Content-Type"
	envTmpPath        = "TMP_PATH"
)

func Proxy(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(1024)

	logger.Info(r.URL.Path, zap.String(logRequestKey, r.Method))

	response := makeRequest(r)

	if err := prepareStorageDirectories(); err != nil {
		panic(err)
	}

	// map download links to handle by proxy
	segments := strings.Split(r.URL.Path, "/")
	if len(segments) >= 3 {
		methodName := segments[2]

		switch methodName {
		case "downloadPdf", "getUpdates":
			// an error reply has no link: pass it on as it is
			responseItems, ok := response.Items.(map[string]any)
			if !ok {
				break
			}
			url, ok := responseItems["link"].(string)
			if !ok || url == "" {
				logger.Info(r.URL.Path, zap.String("warning", "reply has no link"))
				break
			}
			responseItems["link"] = mapUrl(url)

			download(url)
			response.Items = responseItems
		case "questions":
			downloadQuestionImages(&response)
		}
	}

	status := "Error"
	if response.Success {
		status = "Success"
	}

	logger.Info(r.URL.Path,
		zap.String(logResponseKey, status),
		zap.Int("StatusCode", response.StatusCode),
		zap.String("Message", response.Message),
	)

	w.Header().Set(headerContentType, contentType)
	w.WriteHeader(response.StatusCode)
	json.NewEncoder(w).Encode(response)
}

func makeRequest(r *http.Request) types.RemoteResponse {
	var response types.RemoteResponse

	body, err := io.ReadAll(r.Body)
	if err != nil {
		logger.Error("read request body", err)
	}
	defer r.Body.Close()

	if len(body) == 0 {
		var formData = make(map[string]any)
		for fieldName := range r.Form {
			formData[fieldName] = r.FormValue(fieldName)
		}

		body, err = json.Marshal(formData)
		if err != nil {
			logger.Error("json marshal", err)
		}
	}

	client := &http.Client{
		Timeout: 300 * time.Second,
	}

	// forward the path and the query string (e.g. ?nonce=...) unchanged
	target := os.Getenv("REMOTE_URL") + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}

	req, err := http.NewRequest(r.Method, target, bytes.NewBuffer(body))
	if err != nil {
		logger.Error("remote server", err)
		return badGateway(err.Error())
	}

	// forward the client's headers, except hop-by-hop ones and those the
	// proxy sets itself
	for name, values := range r.Header {
		if _, skip := skipHeaders[http.CanonicalHeaderKey(name)]; skip {
			continue
		}
		for _, v := range values {
			req.Header.Add(name, v)
		}
	}

	if os.Getenv("APP_ENV") == "dev" {
		req.Header.Add("Cookie", "XDEBUG_SESSION=PHPSTORM")
	}

	req.Header.Set("Accept", contentType)
	req.Header.Set(headerContentType, contentType)

	res, err := client.Do(req)
	if err != nil {
		logger.Error("trying to access remote server", err)
		return badGateway(err.Error())
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		logger.Error("read remote response", err)
		return badGateway(err.Error())
	}

	if err := json.Unmarshal(resBody, &response); err != nil {
		// the remote answered with something other than JSON (e.g. a
		// plain-text validation error): pass its message on
		response.Message = strings.TrimSpace(string(resBody))
	}
	response.StatusCode = res.StatusCode

	return response
}

// skipHeaders are request headers not copied to the remote request.
var skipHeaders = map[string]struct{}{
	"Accept":              {},
	"Accept-Encoding":     {}, // let the client negotiate compression itself
	"Connection":          {},
	"Content-Length":      {},
	headerContentType:     {},
	"Keep-Alive":          {},
	"Proxy-Authorization": {},
	"Proxy-Connection":    {},
	"Te":                  {},
	"Trailer":             {},
	"Transfer-Encoding":   {},
	"Upgrade":             {},
}

func badGateway(message string) types.RemoteResponse {
	return types.RemoteResponse{
		StatusCode: http.StatusBadGateway,
		Message:    message,
	}
}

func download(url string) {
	segments := strings.Split(url, "/")
	fileName := fmt.Sprintf("%s-%s", segments[len(segments)-2], segments[len(segments)-1])

	err := utils.Download(url, fmt.Sprintf("%s/%s", os.Getenv(envTmpPath), fileName))
	if err != nil {
		logger.Error(err.Error(), err)
	}
}

func downloadQuestionImages(response *types.RemoteResponse) error {
	var questions []types.Question

	byteItems, err := json.Marshal(response.Items)
	if err != nil {
		return err
	}

	json.Unmarshal(byteItems, &questions)
	for qi, q := range questions {
		if len(q.ImgLink) > 0 {
			download(q.ImgLink)

			q.ImgLink = mapUrl(q.ImgLink)
		}

		for ai, a := range q.Answers {
			if len(a.ImgLink) == 0 {
				continue
			}

			download(a.ImgLink)
			q.Answers[ai].ImgLink = mapUrl(a.ImgLink)
		}

		questions[qi] = q
	}

	response.Items = questions

	return nil
}

func mapUrl(url string) string {
	segments := strings.Split(url, "/")

	var newUrl string = fmt.Sprintf("%s:%s", os.Getenv("CLIENT_URL"), os.Getenv("CLIENT_PORT"))
	for i, v := range segments {
		if i <= 2 {
			continue
		}
		newUrl += "/" + v
	}

	return newUrl
}

func prepareStorageDirectories() error {
	path := os.Getenv(envTmpPath)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(path, 0755); err != nil {
			return err
		}
	}

	return nil
}
