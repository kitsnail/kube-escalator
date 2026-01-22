package router

import (
	"fmt"
	"regexp"

	"github.com/kitsnail/kube-escalator/internal/metrics"
	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

// Router handles alert routing
type Router struct {
	routes    []types.Route
	receivers map[string]types.Receiver
	logger    *zap.Logger
}

// NewRouter creates a new router
func NewRouter(routes []types.Route, receivers []types.Receiver, logger *zap.Logger) *Router {
	receiverMap := make(map[string]types.Receiver)
	for _, r := range receivers {
		receiverMap[r.Name] = r
	}

	return &Router{
		routes:    routes,
		receivers: receiverMap,
		logger:    logger,
	}
}

// Route finds the matching receiver for an alert
func (r *Router) Route(alert types.Alert) (*types.Receiver, error) {
	for _, route := range r.routes {
		if r.matchRoute(route, alert) {
			metrics.RouteMatchesTotal.WithLabelValues(route.Name).Inc()
			r.logger.Debug("route matched",
				zap.String("route", route.Name),
				zap.String("receiver", route.Receiver),
				zap.Any("labels", alert.Labels))

			receiver, ok := r.receivers[route.Receiver]
			if !ok {
				return nil, fmt.Errorf("receiver %s not found", route.Receiver)
			}
			return &receiver, nil
		}
	}

	// No route matched
	return nil, fmt.Errorf("no matching route found for alert %s", alert.Labels["alertname"])
}

// matchRoute checks if an alert matches a route's matchers
func (r *Router) matchRoute(route types.Route, alert types.Alert) bool {
	for _, matcher := range route.Matchers {
		if !r.matchLabel(matcher, alert.Labels) {
			return false
		}
	}
	return true
}

// matchLabel checks if a single matcher matches the alert labels
func (r *Router) matchLabel(matcher types.Matcher, labels map[string]string) bool {
	value, ok := labels[matcher.Key]
	if !ok {
		// Label not present, match fails
		return false
	}

	switch matcher.Operator {
	case "=": // Exact match
		return value == matcher.Value
	case "!=": // Not equal
		return value != matcher.Value
	case "=~": // Regex match
		re, err := regexp.Compile(matcher.Value)
		if err != nil {
			r.logger.Error("invalid regex pattern",
				zap.String("pattern", matcher.Value),
				zap.Error(err))
			return false
		}
		return re.MatchString(value)
	case "!~": // Regex not match
		re, err := regexp.Compile(matcher.Value)
		if err != nil {
			r.logger.Error("invalid regex pattern",
				zap.String("pattern", matcher.Value),
				zap.Error(err))
			return false
		}
		return !re.MatchString(value)
	default:
		r.logger.Warn("unknown matcher operator",
			zap.String("operator", matcher.Operator))
		return false
	}
}
