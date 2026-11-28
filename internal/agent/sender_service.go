package agent

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	models "github.com/valeryvash/metrics/internal/model"
)

type SenderService struct {
	client     *http.Client
	serverAddr string
}

func NewSenderService(serverAddr string) *SenderService {
	return &SenderService{client: &http.Client{}, serverAddr: serverAddr}
}

func (s *SenderService) getUpdatePath(m models.Metrics) (string, error) {
	var value string
	switch m.MType {
	case models.Counter:
		value = strconv.FormatInt(*m.Delta, 10)
	case models.Gauge:
		value = strconv.FormatFloat(*m.Value, 'f', -1, 64)
	default:
		return "", fmt.Errorf("%w: %s", models.ErrUnknowMetricType, m.MType)
	}
	return fmt.Sprintf("http://%s/update/%s/%s/%s", s.serverAddr, m.MType, m.ID, value), nil
}

func (s *SenderService) postMetric(path string) error {
	resp, err := s.client.Post(path, "text/plain", nil)
	if err != nil {
		return fmt.Errorf("path [%s] err: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("path [%s] unexpected status: %d", path, resp.StatusCode)
	}

	return nil
}

func (s *SenderService) SendMetrics(m []models.Metrics) error {
	paths := make([]string, 0, len(m))

	for _, v := range m {
		p, err := s.getUpdatePath(v)
		if err != nil {
			return err
		}
		paths = append(paths, p)
	}

	for _, p := range paths {
		if err := s.postMetric(p); err != nil {
			log.Printf("error for path: %s", p)
			return err
		}
	}

	return nil
}
