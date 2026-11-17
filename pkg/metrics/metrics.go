package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

type Metrics struct {
	Registry     *prometheus.Registry
	duration     *prometheus.HistogramVec
	requests     *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
}

func New() *Metrics {
	m := &Metrics{
		Registry: prometheus.NewRegistry(),
		duration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "atm_operation_seconds",
				Help:    "Operation duration",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"layer", "operation", "result"},
		),
		requests: prometheus.NewCounterVec(
			prometheus.CounterOpts{Name: "atm_http_requests_total", Help: "HTTP requests"},
			[]string{"method", "route", "status"},
		),
	}
	m.httpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "atm_http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "error", "status_code"},
	)
	m.Registry.MustRegister(
		m.duration,
		m.requests,
		m.httpDuration,
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	return m
}
func (m *Metrics) Observe(layer, operation string, start time.Time, err error) {
	result := "ok"
	if err != nil {
		result = "error"
	}

	m.duration.WithLabelValues(layer, operation, result).Observe(time.Since(start).Seconds())
}
func (m *Metrics) HTTP(method, route string, status int) {
	m.requests.WithLabelValues(method, route, strconv.Itoa(status)).Inc()
}

func (m *Metrics) HTTPDuration(operation string, status int, duration time.Duration) {
	m.httpDuration.WithLabelValues(operation, strconv.FormatBool(status >= 500 && status < 600), strconv.Itoa(status)).
		Observe(duration.Seconds())
}
