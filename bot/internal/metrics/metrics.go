package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	OutcomeOK    = "ok"
	OutcomeError = "error"
)

var (
	updatesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "bot_updates_total",
	}, []string{"handler", "outcome"})
	updateDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "bot_update_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"handler"})

	broadcastsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "broadcasts_total",
	}, []string{"outcome"})
	broadcastMessagesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "broadcast_messages_total",
	}, []string{"outcome"})
)

func init() {
	for _, outcome := range []string{OutcomeOK, OutcomeError} {
		broadcastsTotal.WithLabelValues(outcome)
		broadcastMessagesTotal.WithLabelValues(outcome)
	}
}

// ObserveUpdate records one handled Telegram update.
func ObserveUpdate(handler string, start time.Time, err error) {
	updatesTotal.WithLabelValues(handler, outcome(err)).Inc()
	updateDuration.WithLabelValues(handler).Observe(time.Since(start).Seconds())
}

// ObserveBroadcast records one /broadcast call.
func ObserveBroadcast(err error) { broadcastsTotal.WithLabelValues(outcome(err)).Inc() }

// ObserveBroadcastMessage records one message sent to one recipient.
func ObserveBroadcastMessage(err error) { broadcastMessagesTotal.WithLabelValues(outcome(err)).Inc() }

// Handler renders every registered collector in Prometheus text format.
func Handler() http.Handler { return promhttp.Handler() }

func outcome(err error) string {
	if err != nil {
		return OutcomeError
	}

	return OutcomeOK
}
