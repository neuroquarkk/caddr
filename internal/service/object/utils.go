package object

import (
	"caddr/internal/metric"
	"errors"
	"mime"
	"net/http"
	"time"
)

const minRateBytes = 64 << 10

func resolveContentType(declared string, first []byte) (string, error) {
	if declared == "" {
		declared = http.DetectContentType(first)
	}
	mt, _, err := mime.ParseMediaType(declared)
	if err != nil {
		return "", errors.New("invalid content type")
	}
	return mt, nil
}

func normalizeContentType(declared string) (string, error) {
	mt, _, err := mime.ParseMediaType(declared)
	if err != nil {
		return "", errors.New("invalid content type")
	}
	return mt, nil
}

func observer(direction string, n int64, d time.Duration) {
	if n < minRateBytes || d <= 0 {
		return
	}
	metric.TransferBytesPerSec.
		WithLabelValues(direction).
		Observe(float64(n) / d.Seconds())
}
