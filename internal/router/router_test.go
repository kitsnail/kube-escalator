package router

import (
	"testing"

	"github.com/kitsnail/kube-escalator/pkg/types"
	"go.uber.org/zap"
)

func TestRouter_Route(t *testing.T) {
	logger := zap.NewNop()

	routes := []types.Route{
		{
			Name: "critical-route",
			Matchers: []types.Matcher{
				{Key: "severity", Operator: "=", Value: "critical"},
			},
			Receiver: "critical-receiver",
		},
		{
			Name: "warning-route",
			Matchers: []types.Matcher{
				{Key: "severity", Operator: "=", Value: "warning"},
			},
			Receiver: "warning-receiver",
		},
		{
			Name: "default-route",
			Matchers: []types.Matcher{},
			Receiver: "default-receiver",
		},
	}

	receivers := []types.Receiver{
		{Name: "critical-receiver", Type: "feishu"},
		{Name: "warning-receiver", Type: "wecom"},
		{Name: "default-receiver", Type: "dingtalk"},
	}

	router := NewRouter(routes, receivers, logger)

	tests := []struct {
		name          string
		alert         types.Alert
		wantReceiver  string
		wantErr       bool
	}{
		{
			name: "match critical route",
			alert: types.Alert{
				Labels: map[string]string{
					"severity": "critical",
					"alertname": "HighCPU",
				},
			},
			wantReceiver: "critical-receiver",
			wantErr:      false,
		},
		{
			name: "match warning route",
			alert: types.Alert{
				Labels: map[string]string{
					"severity": "warning",
					"alertname": "MediumCPU",
				},
			},
			wantReceiver: "warning-receiver",
			wantErr:      false,
		},
		{
			name: "match default route",
			alert: types.Alert{
				Labels: map[string]string{
					"severity": "info",
					"alertname": "InfoAlert",
				},
			},
			wantReceiver: "default-receiver",
			wantErr:      false,
		},
		{
			name: "match default route when no labels",
			alert: types.Alert{
				Labels: map[string]string{
					"alertname": "UnknownAlert",
				},
			},
			wantReceiver: "default-receiver",
			wantErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			receiver, err := router.Route(tt.alert)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Route() error = nil, wantErr %v", tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Route() unexpected error = %v", err)
				return
			}

			if receiver.Name != tt.wantReceiver {
				t.Errorf("Route() receiver = %v, want %v", receiver.Name, tt.wantReceiver)
			}
		})
	}
}

func TestRouter_MatchLabel(t *testing.T) {
	logger := zap.NewNop()
	router := NewRouter(nil, nil, logger)

	tests := []struct {
		name     string
		matcher  types.Matcher
		labels   map[string]string
		wantMatch bool
	}{
		{
			name:     "exact match",
			matcher:  types.Matcher{Key: "severity", Operator: "=", Value: "critical"},
			labels:   map[string]string{"severity": "critical"},
			wantMatch: true,
		},
		{
			name:     "exact not match",
			matcher:  types.Matcher{Key: "severity", Operator: "=", Value: "critical"},
			labels:   map[string]string{"severity": "warning"},
			wantMatch: false,
		},
		{
			name:     "not equal match",
			matcher:  types.Matcher{Key: "severity", Operator: "!=", Value: "critical"},
			labels:   map[string]string{"severity": "warning"},
			wantMatch: true,
		},
		{
			name:     "regex match",
			matcher:  types.Matcher{Key: "namespace", Operator: "=~", Value: "prod-.*"},
			labels:   map[string]string{"namespace": "prod-app"},
			wantMatch: true,
		},
		{
			name:     "regex not match",
			matcher:  types.Matcher{Key: "namespace", Operator: "=~", Value: "prod-.*"},
			labels:   map[string]string{"namespace": "dev-app"},
			wantMatch: false,
		},
		{
			name:     "regex negative match",
			matcher:  types.Matcher{Key: "namespace", Operator: "!~", Value: "prod-.*"},
			labels:   map[string]string{"namespace": "dev-app"},
			wantMatch: true,
		},
		{
			name:     "label not present",
			matcher:  types.Matcher{Key: "severity", Operator: "=", Value: "critical"},
			labels:   map[string]string{},
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := router.matchLabel(tt.matcher, tt.labels)
			if got != tt.wantMatch {
				t.Errorf("matchLabel() = %v, want %v", got, tt.wantMatch)
			}
		})
	}
}

func TestRouter_MultiMatcher(t *testing.T) {
	logger := zap.NewNop()

	routes := []types.Route{
		{
			Name: "multi-matcher-route",
			Matchers: []types.Matcher{
				{Key: "severity", Operator: "=", Value: "critical"},
				{Key: "namespace", Operator: "=~", Value: "prod-.*"},
			},
			Receiver: "multi-receiver",
		},
	}

	receivers := []types.Receiver{
		{Name: "multi-receiver", Type: "feishu"},
	}

	router := NewRouter(routes, receivers, logger)

	tests := []struct {
		name     string
		alert    types.Alert
		wantMatch bool
	}{
		{
			name: "all matchers match",
			alert: types.Alert{
				Labels: map[string]string{
					"severity":  "critical",
					"namespace": "prod-api",
				},
			},
			wantMatch: true,
		},
		{
			name: "first matcher fails",
			alert: types.Alert{
				Labels: map[string]string{
					"severity":  "warning",
					"namespace": "prod-api",
				},
			},
			wantMatch: false,
		},
		{
			name: "second matcher fails",
			alert: types.Alert{
				Labels: map[string]string{
					"severity":  "critical",
					"namespace": "dev-api",
				},
			},
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			receiver, err := router.Route(tt.alert)

			if tt.wantMatch {
				if err != nil {
					t.Errorf("Route() unexpected error = %v", err)
				}
				if receiver == nil || receiver.Name != "multi-receiver" {
					t.Errorf("Route() receiver = %v, want multi-receiver", receiver)
				}
			} else {
				if err == nil {
					t.Errorf("Route() error = nil, want error")
				}
			}
		})
	}
}
