// Package modelstatus defines the fixed, public vocabulary for model failures.
package modelstatus

import "errors"

func Normalize(kind string) string {
	switch kind {
	case "credentials", "permission", "model_unavailable", "billing", "rate_limited", "temporary", "timeout", "canceled", "network", "invalid_request", "empty_response", "refused":
		return kind
	default:
		return "unknown"
	}
}

type Failure struct{ Kind string }

func (f *Failure) Error() string { return "model request failed: " + Normalize(f.Kind) }

// Message never returns provider error text, request data, credentials or URLs.
func Message(err error) string {
	var failure *Failure
	if !errors.As(err, &failure) {
		return "I couldn't finish this request. Check the service logs before retrying; any earlier actions may already have completed."
	}
	var message string
	switch Normalize(failure.Kind) {
	case "credentials":
		message = "The model provider rejected reel-life's API credentials. Check the configured API key."
	case "permission":
		message = "The model provider denied access. Check this API account's permissions."
	case "model_unavailable":
		message = "The configured model is unavailable or retired. Update reel-life's model configuration."
	case "billing":
		message = "The model provider reported a billing or credit problem. Check the API account's billing."
	case "rate_limited":
		message = "The model provider is rate-limiting requests. Wait before trying again."
	case "temporary", "network":
		message = "The model provider could not be reached or is temporarily unavailable. Try again later."
	case "timeout":
		message = "The model request timed out."
	case "canceled":
		message = "The model request was canceled."
	case "invalid_request":
		message = "The model provider rejected the request format or limits. Check reel-life's model configuration."
	case "empty_response":
		message = "The model returned no usable answer. Its output budget may have been exhausted."
	case "refused":
		message = "The model declined to answer this request."
	default:
		message = "The model request failed for an unclassified reason. Check the service logs."
	}
	return message + " Any earlier actions may already have completed; check their status before retrying."
}
