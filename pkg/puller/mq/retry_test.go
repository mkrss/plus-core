package mq

import (
	"testing"
	"time"

	"github.com/mkrss/rabbitmq-go"
)

func TestRetryPolicyValidationAndDelayBounds(t *testing.T) {
	policy := DefaultRetryPolicy()
	if err := policy.Validate(); err != nil {
		t.Fatalf("default policy invalid: %v", err)
	}
	if policy.MaxRetries != 5 || policy.InitialDelay != time.Second || policy.MaxDelay != 30*time.Second {
		t.Fatalf("default policy = %+v, want 5 retries with 1s initial and 30s max delay", policy)
	}
	for _, invalid := range []RetryPolicy{
		{MaxRetries: -1, InitialDelay: time.Second, MaxDelay: time.Second},
		{InitialDelay: time.Microsecond, MaxDelay: time.Second},
		{InitialDelay: time.Second, MaxDelay: time.Millisecond},
	} {
		if err := invalid.Validate(); err == nil {
			t.Errorf("expected invalid policy error for %+v", invalid)
		}
	}

	policy = RetryPolicy{MaxRetries: 5, InitialDelay: 100 * time.Millisecond, MaxDelay: 500 * time.Millisecond}
	for retry := 1; retry <= 10; retry++ {
		delay := policy.delay(retry)
		if delay < 50*time.Millisecond || delay > 500*time.Millisecond {
			t.Errorf("retry %d delay %s outside jittered cap", retry, delay)
		}
	}
}

func TestRetryCount(t *testing.T) {
	tests := []struct {
		name    string
		value   any
		want    int
		wantErr bool
		missing bool
	}{
		{name: "missing is initial delivery", want: 0, missing: true},
		{name: "amqp int32", value: int32(3), want: 3},
		{name: "string", value: "4", want: 4},
		{name: "negative", value: int32(-1), wantErr: true},
		{name: "malformed", value: "many", wantErr: true},
		{name: "unsupported", value: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := rabbitmq.Table{}
			if !tt.missing {
				headers[RetryCountHeader] = tt.value
			}
			count, err := retryCount(headers)
			if (err != nil) != tt.wantErr {
				t.Fatalf("retryCount() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && count != tt.want {
				t.Fatalf("retryCount() = %d, want %d", count, tt.want)
			}
		})
	}
}
