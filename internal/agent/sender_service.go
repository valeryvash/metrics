package agent

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/valeryvash/metrics/internal/config"
	models "github.com/valeryvash/metrics/internal/model"
)

const clientTimeout = 5 * time.Second

type SenderService struct {
	client         *http.Client
	serverAddr     string
	jsonUpdatePath string
}

func NewSenderService(config config.SenderConfig) *SenderService {
	return &SenderService{
		client: &http.Client{
			Timeout: clientTimeout,
		},
		serverAddr:     config.ServerAddress,
		jsonUpdatePath: fmt.Sprintf("http://%s/update", config.ServerAddress),
	}
}

func (s *SenderService) postMetric(body []byte) error {
	//nolint:noctx // TODO: replace for global context usage
	req, err := http.NewRequest(
		http.MethodPost,
		s.jsonUpdatePath,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("failed create request for update metric: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to do request for update metric: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to do request metric, unexpected status: %d", resp.StatusCode)
	}

	return nil
}

func (s *SenderService) SendMetrics(m []models.Metrics) error {
	bodies := make([][]byte, 0, len(m))

	for _, v := range m {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		_, err = w.Write(b)
		if err != nil {
			return err
		}

		err = w.Close()
		if err != nil {
			return err
		}

		bodies = append(bodies, buf.Bytes())
	}

	for _, b := range bodies {
		if err := s.postMetric(b); err != nil {
			return err
		}
	}

	return nil
}
