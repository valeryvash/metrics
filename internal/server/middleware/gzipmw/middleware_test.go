package gzipmw_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/valeryvash/metrics/internal/server/middleware/gzipmw"
)

func gzipData(t *testing.T, data string) []byte {
	t.Helper()

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write([]byte(data))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	return buf.Bytes()
}

func prepareRequest(t *testing.T, body []byte, headers map[string]string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	return req
}

const (
	requestJSON  = `{"id":"Alloc","type":"gauge","value":123}`
	responseJSON = `{"id":"Alloc","value":123}`
	responseHTML = `<html><body>ok</body></html>`
)

func TestGzipMiddleware(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name                string
		requestBody         []byte
		requestHeaders      map[string]string
		handlerStatus       int
		handlerContentType  string
		handlerBody         string
		wantStatus          int
		wantContentEncoding string
		wantBody            string
		wantHandlerBody     string
		wantHandlerCalled   bool
		skipWriteHeader     bool
	}{
		{
			name:                "gzip request decompressed, response not compressed",
			requestBody:         gzipData(t, requestJSON),
			requestHeaders:      map[string]string{"Content-Encoding": "gzip"},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "application/json",
			handlerBody:         responseJSON,
			wantStatus:          http.StatusOK,
			wantContentEncoding: "",
			wantBody:            responseJSON,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "accept gzip, json response compressed",
			requestBody:         []byte(requestJSON),
			requestHeaders:      map[string]string{"Accept-Encoding": "gzip, deflate"},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "application/json",
			handlerBody:         responseJSON,
			wantStatus:          http.StatusOK,
			wantContentEncoding: "gzip",
			wantBody:            responseJSON,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "accept gzip, html response compressed",
			requestBody:         []byte(requestJSON),
			requestHeaders:      map[string]string{"Accept-Encoding": "gzip"},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "text/html",
			handlerBody:         responseHTML,
			wantStatus:          http.StatusOK,
			wantContentEncoding: "gzip",
			wantBody:            responseHTML,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "accept gzip, plain text not compressed",
			requestBody:         []byte(requestJSON),
			requestHeaders:      map[string]string{"Accept-Encoding": "gzip"},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "text/plain",
			handlerBody:         "plain text",
			wantStatus:          http.StatusOK,
			wantContentEncoding: "",
			wantBody:            "plain text",
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "no accept encoding, not compressed",
			requestBody:         []byte(requestJSON),
			requestHeaders:      nil,
			handlerStatus:       http.StatusOK,
			handlerContentType:  "application/json",
			handlerBody:         responseJSON,
			wantStatus:          http.StatusOK,
			wantContentEncoding: "",
			wantBody:            responseJSON,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "accept gzip, non-200 response not compressed",
			requestBody:         []byte(requestJSON),
			requestHeaders:      map[string]string{"Accept-Encoding": "gzip"},
			handlerStatus:       http.StatusBadRequest,
			handlerContentType:  "application/json",
			handlerBody:         `{"message":"bad request"}`,
			wantStatus:          http.StatusBadRequest,
			wantContentEncoding: "",
			wantBody:            `{"message":"bad request"}`,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "accept gzip, empty body not compressed",
			requestBody:         []byte(requestJSON),
			requestHeaders:      map[string]string{"Accept-Encoding": "gzip"},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "application/json",
			handlerBody:         "",
			wantStatus:          http.StatusOK,
			wantContentEncoding: "",
			wantBody:            "",
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "invalid gzip request",
			requestBody:         []byte("not gzip"),
			requestHeaders:      map[string]string{"Content-Encoding": "gzip"},
			handlerStatus:       0,
			handlerContentType:  "",
			handlerBody:         "",
			wantStatus:          http.StatusBadRequest,
			wantContentEncoding: "",
			wantBody:            "",
			wantHandlerBody:     "",
			wantHandlerCalled:   false,
		},
		{
			name:        "gzip both directions",
			requestBody: gzipData(t, requestJSON),
			requestHeaders: map[string]string{
				"Content-Encoding": "gzip",
				"Accept-Encoding":  "gzip",
			},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "application/json",
			handlerBody:         responseJSON,
			wantStatus:          http.StatusOK,
			wantContentEncoding: "gzip",
			wantBody:            responseJSON,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
		},
		{
			name:                "accept gzip, implicit 200 without WriteHeader",
			requestBody:         []byte(requestJSON),
			requestHeaders:      map[string]string{"Accept-Encoding": "gzip"},
			handlerStatus:       http.StatusOK,
			handlerContentType:  "application/json",
			handlerBody:         responseJSON,
			wantStatus:          http.StatusOK,
			wantContentEncoding: "gzip",
			wantBody:            responseJSON,
			wantHandlerBody:     requestJSON,
			wantHandlerCalled:   true,
			skipWriteHeader:     true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var (
				handlerCalled bool
				handlerGot    string
			)

			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlerCalled = true

				b, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				handlerGot = string(b)

				w.Header().Set("Content-Type", testCase.handlerContentType)
				if !testCase.skipWriteHeader {
					w.WriteHeader(testCase.handlerStatus)
				}
				if testCase.handlerBody != "" {
					_, err = w.Write([]byte(testCase.handlerBody))
					assert.NoError(t, err)
				}
			})

			req := prepareRequest(t, testCase.requestBody, testCase.requestHeaders)

			rec := httptest.NewRecorder()
			gzipmw.WithGzip(h).ServeHTTP(rec, req)

			require.Equal(t, testCase.wantHandlerCalled, handlerCalled)
			if testCase.wantHandlerCalled {
				require.Equal(t, testCase.wantHandlerBody, handlerGot)
			}

			require.Equal(t, testCase.wantStatus, rec.Code)
			require.Equal(t, testCase.wantContentEncoding, rec.Header().Get("Content-Encoding"))

			raw := rec.Body.Bytes()

			if testCase.wantContentEncoding == "gzip" {
				require.Equal(t, strconv.Itoa(len(raw)), rec.Header().Get("Content-Length"))

				zr, err := gzip.NewReader(bytes.NewReader(raw))
				require.NoError(t, err)

				decoded, err := io.ReadAll(zr)
				require.NoError(t, err)
				require.NoError(t, zr.Close())

				require.Equal(t, testCase.wantBody, string(decoded))
			} else {
				require.Equal(t, testCase.wantBody, string(raw))
			}
			if testCase.wantHandlerCalled {
				require.Equal(t, testCase.handlerContentType, rec.Header().Get("Content-Type"))
			}
		})
	}
}
