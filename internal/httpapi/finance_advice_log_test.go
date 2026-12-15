package httpapi

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"testing"

	"learnos/internal/ai"
)

func TestFinanceAdviceErrorLog(t *testing.T) {
	var buf bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&buf)
	private := errors.New("private bill")
	logFinanceAdviceError("refresh", &ai.ProviderError{Code: ai.ErrRateLimited, StatusCode: 429, Err: private})
	logFinanceAdviceError("get", fmt.Errorf("private response: %w", ai.ErrInvalidResponse))
	logFinanceAdviceError("get", private)
	got := buf.String()
	if strings.Contains(got, "private") ||
		!strings.Contains(got, "operation=refresh error_type=*ai.ProviderError code=ai rate limited status_code=429") ||
		!strings.Contains(got, " err=ai invalid response") || !strings.Contains(got, " err=unknown") {
		t.Fatal("unexpected finance advice logging or sensitive data exposure")
	}
}
