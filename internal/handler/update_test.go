package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/valeryvash/metrics/internal/handler"
	hMock "github.com/valeryvash/metrics/internal/handler/mocks"
	models "github.com/valeryvash/metrics/internal/model"
)

func TestUpdateHandler(t *testing.T) {

	for _, testCase := range []struct {
		name       string
		path       string
		service    func(m *hMock.Service)
		wantStatus int
	}{
		{
			name: "success update gauge",
			path: "/update/gauge/Alloc/123.00",
			service: func(m *hMock.Service) {
				metric, _ := models.NewMetric(models.Gauge, "Alloc", "123.00")
				m.EXPECT().UpdateMetric(metric).Times(1).Return(nil)
			},
			wantStatus: 200,
		},
		{
			name: "success update counter",
			path: "/update/counter/PullAmount/123",
			service: func(m *hMock.Service) {
				metric, _ := models.NewMetric(models.Counter, "PullAmount", "123")
				m.EXPECT().UpdateMetric(metric).Times(1).Return(nil)
			},
			wantStatus: 200,
		},
		{
			name:       "fail update - unknown metric type",
			path:       "/update/buzzer/asdfdsfe/123",
			service:    func(m *hMock.Service) {},
			wantStatus: 400,
		},
		{
			name:       "fail update - empty metric name",
			path:       "/update/counter//123",
			service:    func(m *hMock.Service) {},
			wantStatus: 404,
		},
		{
			name:       "fail update - empty path after update",
			path:       "/update/",
			service:    func(m *hMock.Service) {},
			wantStatus: 404,
		},
		{
			name:       "fail update - no \"update\" in path",
			path:       "/upd",
			service:    func(m *hMock.Service) {},
			wantStatus: 404,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, testCase.path, nil)
			w := httptest.NewRecorder()

			mockService := hMock.NewService(t)

			testCase.service(mockService)

			h := handler.NewHandler(mockService)

			h.Update(w, r)

			_, err := io.ReadAll(w.Result().Body)
			require.NoError(t, err)

			require.Equal(t, testCase.wantStatus, w.Result().StatusCode)
		})
	}
}
