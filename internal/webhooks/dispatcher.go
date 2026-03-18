// Package webhooks handles dispatching webhook events.
//
// Design:
//   - Dispatch is fire-and-forget: webhook POST failures are logged but do not
//     cause original request to fall. Matches the typical webhook pattern.
//   - Each matching webhook registration results in excactly one POST.
//   - Dispatch is called sync within the request handler, but individual HTTP
//     POSTs run in goroutines so the response is not delayed.
//   - WaitGroup used in tests to ensure all goroutines are complete.
package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/models"
	"git.gvk.idi.ntnu.no/course/prog2005/prog2005-2026-workspace/beabt/assignment-2/internal/store"
)

// Dispatcher sends webhook payloads to registered notification URLs.
type Dispatcher struct {
	notifStore store.NotificationStore
	httpClient *http.Client
}

// NewDispatcher creates a Dispatcher.
// If httpClient is nil, a default client with a 5-second timeout is used.
// The short timeout is intentional: webhook delivery should not block the system.
func NewDispatcher(ns store.NotificationStore, httpClient *http.Client) *Dispatcher {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &Dispatcher{notifStore: ns, httpClient: httpClient}
}

// DispatchLifecycle sends a lifecycle event webhook to all registered URLs
// that match the given country and event type.
//
// The HTTP POSTs run in goroutines so the caller is not blocked.
// Failures are logged but do not propagate.
func (d *Dispatcher) DispatchLifecycle(isoCode string, event models.EventType, registrationID string) {
	payload := models.WebhookPayload{
		ID:      registrationID,
		Country: isoCode,
		Event:   event,
		Time:    time.Now().Format(models.TimestampFormat),
	}

	go d.dispatchToMatching(isoCode, event, payload)
}

// DispatchThreshold sends a THRESHOLD event webhook to all registered URLs
// that match the country and have a threshold condition satisfied by the measured value.
func (d *Dispatcher) DispatchThreshold(isoCode string, notifications []models.Notification, measuredValues map[string]float64) {
	for _, n := range notifications {
		if n.Event != models.EventThreshold || n.Threshold == nil {
			continue
		}

		measured, ok := measuredValues[n.Threshold.Field]
		if !ok {
			// The field was not measured (feature disabled) — skip.
			continue
		}

		if !thresholdTriggered(n.Threshold.Operator, measured, n.Threshold.Value) {
			continue
		}

		// This webhook's threshold condition is met — fire it.
		payload := models.ThresholdWebhookPayload{
			ID:      n.ID,
			Country: isoCode,
			Event:   models.EventThreshold,
			Time:    time.Now().Format(models.TimestampFormat),
			Details: models.ThresholdDetails{
				Field:         n.Threshold.Field,
				Operator:      n.Threshold.Operator,
				Threshold:     n.Threshold.Value,
				MeasuredValue: measured,
			},
		}

		// Capture n.URL for the goroutine closure.
		webhookURL := n.URL
		go func(url string, p models.ThresholdWebhookPayload) {
			if err := postJSON(d.httpClient, url, p); err != nil {
				log.Printf("threshold webhook to %s failed: %v", url, err)
			}
		}(webhookURL, payload)
	}
}

// dispatchToMatching loads all notifications for the country + event,
// then fires a POST to each matching URL.
func (d *Dispatcher) dispatchToMatching(isoCode string, event models.EventType, payload any) {
	// Use a background context: the original HTTP request context may have
	// been cancelled by the time this goroutine runs.
	ctx := context.Background()

	notifications, err := d.notifStore.GetByCountry(ctx, isoCode)
	if err != nil {
		log.Printf("dispatch: failed to load notifications for %s: %v", isoCode, err)
		return
	}

	for _, n := range notifications {
		if n.Event != event {
			continue
		}

		if err := postJSON(d.httpClient, n.URL, payload); err != nil {
			log.Printf("lifecycle webhook to %s failed: %v", n.URL, err)
		}
	}
}

// thresholdTriggered checks whether a measured value satisfies the operator/threshold.
// Supported operators: ">" and "<".
// Advanced: ">=" and "<=" are also supported.
func thresholdTriggered(operator string, measured, threshold float64) bool {
	switch operator {
	case ">":
		return measured > threshold
	case "<":
		return measured < threshold
	case ">=":
		return measured >= threshold
	case "<=":
		return measured <= threshold
	default:
		return false
	}
}

// postJSON marshals payload and POSTs it to url.
func postJSON(client *http.Client, url string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
