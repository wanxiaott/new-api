package types

import (
	"errors"
	"testing"
)

func TestNewAPIErrorSetMessageUpdatesOpenAIErrorPayload(t *testing.T) {
	err := NewOpenAIError(errors.New("upstream failed (request id: req-upstream)"), ErrorCodeBadResponseStatusCode, 502)

	err.SetMessage("upstream failed (request id: req-local)")

	if got := err.Error(); got != "upstream failed (request id: req-local)" {
		t.Fatalf("Error() = %q", got)
	}
	openAIError := err.ToOpenAIError()
	if got := openAIError.Message; got != "upstream failed (request id: req-local)" {
		t.Fatalf("ToOpenAIError().Message = %q", got)
	}
}

func TestNewAPIErrorSetMessageUpdatesClaudeErrorPayload(t *testing.T) {
	err := WithClaudeError(ClaudeError{
		Type:    "upstream_error",
		Message: "upstream failed (request id: req-upstream)",
	}, 502)

	err.SetMessage("upstream failed (request id: req-local)")

	if got := err.Error(); got != "upstream failed (request id: req-local)" {
		t.Fatalf("Error() = %q", got)
	}
	claudeError := err.ToClaudeError()
	if got := claudeError.Message; got != "upstream failed (request id: req-local)" {
		t.Fatalf("ToClaudeError().Message = %q", got)
	}
}

func TestNewAPIErrorSetMessageUpdatesPointerRelayError(t *testing.T) {
	relayError := &OpenAIError{
		Message: "upstream failed",
		Type:    "upstream_error",
		Code:    "upstream_error",
	}
	err := &NewAPIError{
		Err:        errors.New(relayError.Message),
		RelayError: relayError,
		errorType:  ErrorTypeOpenAIError,
		errorCode:  ErrorCodeBadResponseStatusCode,
		StatusCode: 502,
	}

	err.SetMessage("local failed")

	if relayError.Message != "local failed" {
		t.Fatalf("RelayError.Message = %q", relayError.Message)
	}
	if got := err.ToOpenAIError().Message; got != "local failed" {
		t.Fatalf("ToOpenAIError().Message = %q", got)
	}
}
