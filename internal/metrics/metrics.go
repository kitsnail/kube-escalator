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

	// Phase 3 Metrics

	// AlertsSilencedTotal counts alerts that were silenced
	AlertsSilencedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kube_escalator_alerts_silenced_total",
		Help: "Total number of alerts silenced",
	}, []string{"silence_rule"})

	// AlertsInhibitedTotal counts alerts that were inhibited
	AlertsInhibitedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kube_escalator_alerts_inhibited_total",
		Help: "Total number of alerts inhibited",
	}, []string{"source_alert"})

	// AlertsDuplicatedTotal counts duplicate alerts
	AlertsDuplicatedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "kube_escalator_alerts_duplicated_total",
		Help: "Total number of duplicate alerts dropped",
	})

	// AlertsEscalatedTotal counts escalated alerts
	AlertsEscalatedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "kube_escalator_alerts_escalated_total",
		Help: "Total number of alerts escalated",
	}, []string{"level"})

	// ActiveSilenceRules tracks active silence rules
	ActiveSilenceRules = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "kube_escalator_active_silence_rules",
		Help: "Number of active silence rules",
	})

	// TrackedAlertsForEscalation tracks alerts being monitored for escalation
	TrackedAlertsForEscalation = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "kube_escalator_tracked_alerts_escalation",
		Help: "Number of alerts tracked for escalation",
	})
)
