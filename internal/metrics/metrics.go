package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var HttpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "http_requests_total",
}, []string{"method", "route", "status"})

var HttpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name: "http_request_duration_seconds"}, []string{"method", "route"})

var MonitorChecksTotal = promauto.NewCounterVec(prometheus.CounterOpts{Name: "monitor_checks_total"}, []string{"result"})

var MonitorCheckDuration = promauto.NewHistogram(prometheus.HistogramOpts{Name: "monitor_check_duration_seconds"})
