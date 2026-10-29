package handler

import (
	"context"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type Check struct {
	Name   string
	Pinger Pinger
}

type Handler struct {
	reg          *prometheus.Registry
	checks       []Check
	shuttingDown atomic.Bool
}

func New(reg *prometheus.Registry, checks ...Check) *Handler {
	return &Handler{
		reg:    reg,
		checks: checks,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /metrics",
		promhttp.HandlerFor(h.reg, promhttp.HandlerOpts{}),
	)
	mux.HandleFunc("GET /health/live", h.live)
	mux.HandleFunc("GET /health/ready", h.ready)
}

func (h *Handler) SetShuttingDown() {
	h.shuttingDown.Store(true)
}

func (h *Handler) live(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if h.shuttingDown.Load() {
		http.Error(w, "shutting down", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	for _, c := range h.checks {
		if err := c.Pinger.Ping(ctx); err != nil {
			log.Printf("readiness: %s check failed: %v\n", c.Name, err)
			http.Error(w, c.Name+" unavailable",
				http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}
