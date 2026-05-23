package common

import (
	"reflect"
	"testing"
)

func TestExtractRequestIdsFromMessage(t *testing.T) {
	message := "upstream failed (request id: req-one) and again ( REQUEST_ID : req-two ) plus (request-id: req-three)"
	want := []string{"req-one", "req-two", "req-three"}

	got := ExtractRequestIdsFromMessage(message)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ExtractRequestIdsFromMessage() = %#v, want %#v", got, want)
	}
}

func TestStripRequestIdsFromMessage(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    string
	}{
		{
			name:    "single request id",
			message: "upstream failed (request id: req-upstream)",
			want:    "upstream failed",
		},
		{
			name:    "multiple request ids",
			message: "upstream failed (request id: req-one) (request_id: req-two)",
			want:    "upstream failed",
		},
		{
			name:    "preserve non request id parentheses",
			message: "upstream failed (quota exceeded) (request-id: req-upstream)",
			want:    "upstream failed (quota exceeded)",
		},
		{
			name:    "no request id",
			message: "upstream failed",
			want:    "upstream failed",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := StripRequestIdsFromMessage(test.message)
			if got != test.want {
				t.Fatalf("StripRequestIdsFromMessage() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestMessageWithRequestIdReplacesExistingRequestIds(t *testing.T) {
	got := MessageWithRequestId("upstream failed (request id: req-upstream)", "req-local")
	want := "upstream failed (request id: req-local)"
	if got != want {
		t.Fatalf("MessageWithRequestId() = %q, want %q", got, want)
	}
}

func TestMessageWithRequestIdHandlesEmptyId(t *testing.T) {
	got := MessageWithRequestId("upstream failed (request id: req-upstream)", "")
	want := "upstream failed"
	if got != want {
		t.Fatalf("MessageWithRequestId() = %q, want %q", got, want)
	}
}
