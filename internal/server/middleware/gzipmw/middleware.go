package gzipmw

import (
	"bytes"
	"compress/gzip"
	"maps"
	"net/http"
	"strconv"
	"strings"
)

const (
	headerAcceptEncoding  = "Accept-Encoding"
	headerContentEncoding = "Content-Encoding"
	headerContentType     = "Content-Type"
	headerContentLength   = "Content-Length"
)

func WithGzip(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentEncoding := r.Header.Get(headerContentEncoding)
		sendsGzip := strings.Contains(contentEncoding, "gzip")
		if sendsGzip {
			cr, err := newCompressReader(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			r.Body = cr
			r.Header.Del(headerContentEncoding)
			r.Header.Del(headerContentLength)

			defer cr.Close()
		}

		if !strings.Contains(strings.ToLower(r.Header.Get(headerAcceptEncoding)), "gzip") {
			h.ServeHTTP(w, r)
			return
		}

		rec := newResponseRecorder()
		h.ServeHTTP(rec, r)

		headers := rec.snapshot
		if headers == nil {
			headers = rec.header
		}

		body := rec.body.Bytes()
		contentType := headers.Get(headerContentType)
		compressible := rec.status == http.StatusOK &&
			len(body) > 0 &&
			(strings.HasPrefix(contentType, "application/json") ||
				strings.HasPrefix(contentType, "text/html"))

		if !compressible {
			writeResponse(w, rec.status, headers, body)
			return
		}

		var out bytes.Buffer
		zw := gzip.NewWriter(&out)
		if _, err := zw.Write(body); err != nil {
			writeResponse(w, http.StatusInternalServerError, http.Header{}, nil)
			return
		}
		if err := zw.Close(); err != nil {
			writeResponse(w, http.StatusInternalServerError, http.Header{}, nil)
			return
		}

		w.Header().Del(headerContentLength)
		headers.Del(headerContentLength)
		headers.Set(headerContentEncoding, "gzip")
		headers.Set(headerContentLength, strconv.Itoa(out.Len()))

		writeResponse(w, rec.status, headers, out.Bytes())
	})
}

func writeResponse(w http.ResponseWriter, status int, headers http.Header, body []byte) {
	maps.Copy(w.Header(), headers)

	w.WriteHeader(status)
	if len(body) > 0 {
		_, _ = w.Write(body)
	}
}
