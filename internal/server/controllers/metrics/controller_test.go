package metrics_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	models "github.com/valeryvash/metrics/internal/model"
	"github.com/valeryvash/metrics/internal/server/controllers/metrics"
	hMock "github.com/valeryvash/metrics/internal/server/controllers/metrics/mocks"
)

func TestUpdateHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Parallel()

	for _, testCase := range []struct {
		name       string
		method     string
		path       string
		service    func(m *hMock.Service)
		wantStatus int
	}{
		{
			name:   "success update gauge",
			path:   "/update/gauge/Alloc/123.00",
			method: http.MethodPost,
			service: func(m *hMock.Service) {
				metric, _ := models.NewMetric(models.Gauge, "Alloc", "123.00")
				m.EXPECT().UpdateMetric(metric).Times(1).Return(nil)
			},
			wantStatus: 200,
		},
		{
			name:   "wrong method - 404",
			path:   "/update/gauge/Alloc/123.00",
			method: http.MethodPatch,
			service: func(_ *hMock.Service) {
			},
			wantStatus: 404,
		},
		{
			name:   "success update counter",
			path:   "/update/counter/PullAmount/123",
			method: http.MethodPost,
			service: func(m *hMock.Service) {
				metric, _ := models.NewMetric(models.Counter, "PullAmount", "123")
				m.EXPECT().UpdateMetric(metric).Times(1).Return(nil)
			},
			wantStatus: 200,
		},
		{
			name:       "fail update - unknown metric type",
			path:       "/update/buzzer/asdfdsfe/123",
			method:     http.MethodPost,
			service:    func(_ *hMock.Service) {},
			wantStatus: 400,
		},
		{
			name:       "fail update - empty metric name",
			path:       "/update/counter//123",
			method:     http.MethodPost,
			service:    func(_ *hMock.Service) {},
			wantStatus: 400,
		},
		{
			name:       "fail update - empty path after update",
			path:       "/update/",
			method:     http.MethodPost,
			service:    func(_ *hMock.Service) {},
			wantStatus: 404,
		},
		{
			name:       "fail update - no \"update\" in path",
			path:       "/upd",
			method:     http.MethodPost,
			service:    func(_ *hMock.Service) {},
			wantStatus: 404,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequest(testCase.method, testCase.path, nil)
			w := httptest.NewRecorder()

			mockService := hMock.NewService(t)

			testCase.service(mockService)

			c := metrics.NewController(mockService)

			e := gin.New()
			c.RegisterController(e)

			e.ServeHTTP(w, r)

			_, err := io.ReadAll(w.Result().Body)
			require.NoError(t, err)

			require.Equal(t, testCase.wantStatus, w.Result().StatusCode)
		})
	}
}

func TestGetByNameHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Parallel()

	for _, testCase := range []struct {
		name       string
		path       string
		method     string
		service    func(m *hMock.Service)
		wantStatus int
	}{
		{
			name:   "success get gauge",
			path:   "/value/gauge/Alloc",
			method: http.MethodGet,
			service: func(m *hMock.Service) {
				outMetric, _ := models.NewMetric(models.Gauge, "Alloc", "123.0")
				m.EXPECT().GetMetricByTypeAndName(models.Gauge, "Alloc").Times(1).Return(outMetric, nil)
			},
			wantStatus: 200,
		},
		{
			name:   "success get counter",
			path:   "/value/counter/PullAmount",
			method: http.MethodGet,
			service: func(m *hMock.Service) {
				outMetric, _ := models.NewMetric(models.Gauge, "PullAmount", "123")
				m.EXPECT().GetMetricByTypeAndName(models.Counter, "PullAmount").Times(1).Return(outMetric, nil)
			},
			wantStatus: 200,
		},
		{
			name:       "fail to get - unknown metric type",
			path:       "/value/buzzer/asdfdsfe",
			method:     http.MethodGet,
			service:    func(_ *hMock.Service) {},
			wantStatus: 400,
		},
		{
			name:       "fail to get - empty counter name",
			path:       "/value/counter",
			method:     http.MethodGet,
			service:    func(_ *hMock.Service) {},
			wantStatus: 404,
		},
		{
			name:       "fail to patch",
			path:       "/value/counter",
			method:     http.MethodPatch,
			service:    func(_ *hMock.Service) {},
			wantStatus: 404,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequest(testCase.method, testCase.path, nil)
			w := httptest.NewRecorder()

			mockService := hMock.NewService(t)

			testCase.service(mockService)

			c := metrics.NewController(mockService)

			e := gin.New()
			c.RegisterController(e)

			e.ServeHTTP(w, r)

			_, err := io.ReadAll(w.Result().Body)
			require.NoError(t, err)

			require.Equal(t, testCase.wantStatus, w.Result().StatusCode)
		})
	}
}

func TestGetAllHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Parallel()

	for _, testCase := range []struct {
		name       string
		path       string
		method     string
		service    func(m *hMock.Service)
		wantStatus int
	}{
		{
			name:   "success get all",
			path:   "/",
			method: http.MethodGet,
			service: func(m *hMock.Service) {
				f := 128.00
				d := int64(128)
				outMetric := []models.Metrics{
					{
						ID:    "name1",
						MType: models.Gauge,
						Value: &f,
					},
					{
						ID:    "name2",
						MType: models.Counter,
						Delta: &d,
					},
				}
				m.EXPECT().GetAllMetrics().Times(1).Return(outMetric, nil)
			},
			wantStatus: 200,
		},
		{
			name:   "fail get - service error",
			path:   "/",
			method: http.MethodGet,
			service: func(m *hMock.Service) {
				m.EXPECT().GetAllMetrics().Times(1).Return(nil, errors.New("error"))
			},
			wantStatus: 500,
		},
		{
			name:       "fail to patch",
			path:       "/",
			method:     http.MethodPatch,
			service:    func(_ *hMock.Service) {},
			wantStatus: 404,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			r := httptest.NewRequest(testCase.method, testCase.path, nil)
			w := httptest.NewRecorder()

			mockService := hMock.NewService(t)

			testCase.service(mockService)

			c := metrics.NewController(mockService)

			e := gin.New()
			c.RegisterController(e)

			e.ServeHTTP(w, r)

			_, err := io.ReadAll(w.Result().Body)
			require.NoError(t, err)

			require.Equal(t, testCase.wantStatus, w.Result().StatusCode)
			if testCase.wantStatus == http.StatusOK {
				body := w.Body.String()
				require.Contains(t, body, "name1")
				require.Contains(t, body, "name2")
			}
		})
	}
}
