package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	mLogging "github.com/valeryvash/metrics/internal/server/middleware/logging"
)

func TestWithLogging(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	type want struct {
		status      int
		logContains map[string]any
	}

	tests := []struct {
		name string
		h    func(e *gin.Engine)
		req  *http.Request
		want want
	}{
		{
			name: "test run #1",
			h: func(e *gin.Engine) {
				e.POST("/url/tobe/logged", func(ctx *gin.Context) {
					ctx.String(http.StatusCreated, string(make([]byte, 6)))
				})
			},
			req: httptest.NewRequest(http.MethodPost, "/url/tobe/logged", nil),
			want: want{
				status: http.StatusCreated,
				logContains: map[string]any{
					"level":           "INFO",
					"URI":             "/url/tobe/logged",
					"method":          http.MethodPost,
					"response_status": float64(http.StatusCreated),
					"response_size":   float64(6),
				},
			},
		},
		{
			name: "test run #2",
			h: func(e *gin.Engine) {
				e.PATCH("/url/tobe/logged/again", func(ctx *gin.Context) {
					ctx.String(http.StatusForbidden, string(make([]byte, 128)))
				})
			},
			req: httptest.NewRequest(http.MethodPatch, "/url/tobe/logged/again", nil),
			want: want{
				status: http.StatusForbidden,
				logContains: map[string]any{
					"level":           "INFO",
					"URI":             "/url/tobe/logged/again",
					"method":          http.MethodPatch,
					"response_status": float64(http.StatusForbidden),
					"response_size":   float64(128),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))

			e := gin.New()
			e.Use(mLogging.NewLogging(logger).WithLogging)

			tt.h(e)

			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, tt.req)

			t.Log("test log", logs.String())

			require.Equal(t, tt.want.status, rec.Result().StatusCode)

			var logMap map[string]any
			err := json.Unmarshal(logs.Bytes(), &logMap)
			require.NoError(t, err)

			for k, v := range tt.want.logContains {
				temp, ok := logMap[k]
				require.Truef(t, ok, "element key %s value %s not found in log", k, v)
				require.Equal(t, v, temp)
			}

			v, ok := logMap["duration"]
			require.True(t, ok)
			require.NotZero(t, v)
		})
	}
}
