package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// AlertsReceivedTotal counts total alerts received
	AlertsReceivedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "kube_escalator_alerts_received_total",
		Help: "Total number of alerts received",
	})

	// AlertsSentTotal counts alerts sent by channel and status
	AlertsSentTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kube_escalator_alerts_sent_total",
		Help: "Total number of alerts sent",
	}, []string{"channel", "status"}) // status: success, failed

	// AlertProcessingDuration measures alert processing latency
	AlertProcessingDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "kube_escalator_alert_processing_duration_seconds",
		Help:    "Alert processing duration in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"handler"})

	// RouteMatchesTotal counts route matches
	RouteMatchesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kube_escalator_route_matches_total",
		Help: "Total number of route matches",
	}, []string{"route"})
)
