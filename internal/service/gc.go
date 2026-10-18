package service

import (
	"context"
	"log"
	"time"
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
			for {
				ok, err := s.db.ReapOne(ctx, grace, s.blob.Delete)
				if err != nil {
					log.Printf("gc error: %v\n", err)
					break
				}
				if !ok {
					break
				}
			}
		}
	}
}
