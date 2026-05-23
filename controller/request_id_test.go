package controller

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

func TestNormalizeRelayErrorMessageCapturesAndStripsUpstreamRequestId(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	err := types.NewOpenAIError(errors.New("upstream failed (request id: req-one) (request_id: req-two)"), types.ErrorCodeBadResponseStatusCode, 502)

	message := normalizeRelayErrorMessage(c, err)

	if message != "upstream failed" {
		t.Fatalf("normalizeRelayErrorMessage() = %q", message)
	}
	if got := err.Error(); got != "upstream failed" {
		t.Fatalf("err.Error() = %q", got)
	}
	if got := c.GetString(common.UpstreamRequestIdKey); got != "req-two" {
		t.Fatalf("upstream request id = %q", got)
	}
}

func TestNormalizeRelayErrorMessageKeepsExistingUpstreamRequestId(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(common.UpstreamRequestIdKey, "header-req")
	err := types.NewOpenAIError(errors.New("upstream failed (request id: body-req)"), types.ErrorCodeBadResponseStatusCode, 502)

	message := normalizeRelayErrorMessage(c, err)

	if message != "upstream failed" {
		t.Fatalf("normalizeRelayErrorMessage() = %q", message)
	}
	if got := c.GetString(common.UpstreamRequestIdKey); got != "header-req" {
		t.Fatalf("upstream request id = %q", got)
	}
}
