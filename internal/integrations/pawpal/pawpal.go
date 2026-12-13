package pawpal

import (
	"crypto/subtle"
	"fmt"
	"math"
)

type WebhookOutcome string

const (
	WebhookUnauthorized WebhookOutcome = "unauthorized"
	WebhookMalformed    WebhookOutcome = "malformed"
	WebhookApproved     WebhookOutcome = "approved"
)

type WebhookVerification struct {
	Outcome WebhookOutcome
	OrderID int64
}

func CreateCheckoutURL(orderID int64) string {
	return fmt.Sprintf("https://pawpal.example/checkout?orderId=%d", orderID)
}

func VerifyWebhook(providedKey string, expectedKey string, payload any) WebhookVerification {
	if subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
		return WebhookVerification{Outcome: WebhookUnauthorized}
	}
	payloadRecord, ok := payload.(map[string]any)
	if !ok {
		return WebhookVerification{Outcome: WebhookMalformed}
	}
	orderID, ok := payloadRecord["orderId"].(float64)
	if !ok || !canConvertToPosInt(orderID) {
		return WebhookVerification{Outcome: WebhookMalformed}
	}
	status, ok := payloadRecord["status"].(string)
	if !ok || status != "approved" {
		return WebhookVerification{Outcome: WebhookMalformed}
	}

	return WebhookVerification{Outcome: WebhookApproved, OrderID: int64(orderID)}
}

func canConvertToPosInt(f float64) bool {
	// 1. Reject NaN and Infinity
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return false
	}

	// 2. Check bounds (math.MaxInt64 rounds up to 1<<63 in float64, so use >=)
	if f < 0 || f > math.Pow(2, 53) {
		return false
	}

	// 3. Check if it has no fractional part
	if math.Trunc(f) != f {
		return false
	}

	return true
}
