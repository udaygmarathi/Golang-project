package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"route", "method", "status"},
	)

	httpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"route", "method", "status"},
	)

	ordersProducedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "orders_produced_total",
			Help: "Number of order-created messages produced",
		},
	)

	ordersConsumedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "orders_consumed_total",
			Help: "Number of order-created messages consumed",
		},
	)

	statusTransitionsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "status_transitions_total",
			Help: "Count of status transitions",
		},
		[]string{"from", "to"},
	)

	pipelineStepDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "pipeline_step_duration_seconds",
			Help:    "Duration of pipeline steps",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"step"},
	)
)

func Init() {
	prometheus.MustRegister(
		httpRequestsTotal,
		httpDuration,
		ordersProducedTotal,
		ordersConsumedTotal,
		statusTransitionsTotal,
		pipelineStepDuration,
	)
}

func ObserveHTTP(route, method string, status int, dur time.Duration) {
	s := strconv.Itoa(status)
	httpRequestsTotal.WithLabelValues(route, method, s).Inc()
	httpDuration.WithLabelValues(route, method, s).Observe(dur.Seconds())
}

func IncOrdersProduced() {
	ordersProducedTotal.Inc()
}

func IncOrdersConsumed() {
	ordersConsumedTotal.Inc()
}

func IncTransition(from, to string) {
	statusTransitionsTotal.WithLabelValues(from, to).Inc()
}

func ObserveStep(step string, dur time.Duration) {
	pipelineStepDuration.WithLabelValues(step).Observe(dur.Seconds())
}
