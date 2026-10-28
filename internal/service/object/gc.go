package object

import (
	"context"
	"log"
	"time"

	"caddr/internal/metric"
)

func (s *Service) RunGC(
	ctx context.Context,
	interval, grace time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			outcome := "success"
			for {
				size, ok, err := s.db.ReapOne(ctx, grace, s.blob.Delete)
				if err != nil {
					log.Printf("gc error: %v\n", err)
					outcome = "error"
					break
				}
				if !ok {
					break
				}
				metric.GCReclaimedBytes.Add(float64(size))
			}
			metric.GCRuns.WithLabelValues(outcome).Inc()
		}
	}
}
