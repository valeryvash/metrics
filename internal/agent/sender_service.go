package agent

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/valeryvash/metrics/internal/config"
	models "github.com/valeryvash/metrics/internal/model"
)

const clientTimeout = 5 * time.Second

type SenderService struct {
	client     *http.Client
	serverAddr string
}

func NewSenderService(config config.SenderConfig) *SenderService {
	return &SenderService{
		client: &http.Client{
			Timeout: clientTimeout,
		},
		serverAddr: config.ServerAddress,
	}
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
	//nolint:noctx // TODO: replace for global context usage
	req, err := http.NewRequest(http.MethodPost, path, nil)
	if err != nil {
		return fmt.Errorf("path [%s] new request err: %w", path, err)
	}
	req.Header.Set("Content-Type", "text/plain")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("path [%s] client do err: %w", path, err)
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
			return err
		}
	}

	return nil
}
