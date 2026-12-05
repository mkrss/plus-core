package mq

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/mkrss/rabbitmq-go"
)

const (
	RetryExchangeName       = "puller.compensate.retry"
	RetryQueueName          = "puller.compensate.retry.queue"
	DeadLetterExchangeName  = "puller.compensate.dlx"
	DeadLetterQueueName     = "puller.compensate.dlq"
	RetryCountHeader        = "x-plus-core-retry-count"
	FailureReasonHeader     = "x-plus-core-failure-reason"
	RetryReasonHandlerError = "handler_error"
	RetryReasonInvalidJSON  = "invalid_json"
	RetryReasonInvalidCount = "invalid_retry_count"
	RetryReasonExhausted    = "retry_limit_exceeded"
)

// RetryPolicy bounds handler retries and spaces them with equal-jitter
// exponential backoff. MaxRetries counts retries after the initial delivery.
type RetryPolicy struct {
	MaxRetries   int
	InitialDelay time.Duration
	MaxDelay     time.Duration
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:   5,
		InitialDelay: time.Second,
		MaxDelay:     30 * time.Second,
	}
}

func (policy RetryPolicy) Validate() error {
	if policy.MaxRetries < 0 {
		return errors.New("rabbitmq max retries cannot be negative")
	}
	if policy.InitialDelay < time.Millisecond {
		return errors.New("rabbitmq retry initial delay must be at least 1ms")
	}
	if policy.MaxDelay < policy.InitialDelay {
		return errors.New("rabbitmq retry max delay must be greater than or equal to initial delay")
	}
	return nil
}

func (policy RetryPolicy) delay(retryNumber int) time.Duration {
	delay := policy.InitialDelay
	for n := 1; n < retryNumber && delay < policy.MaxDelay; n++ {
		if delay > policy.MaxDelay/2 {
			delay = policy.MaxDelay
		} else {
			delay *= 2
		}
	}
	if delay > policy.MaxDelay {
		delay = policy.MaxDelay
	}
	minimum := delay / 2
	span := int64(delay-minimum) + 1
	return minimum + time.Duration(rand.Int64N(span))
}

func retryCount(headers rabbitmq.Table) (int, error) {
	value, exists := headers[RetryCountHeader]
	if !exists {
		return 0, nil
	}
	var count int64
	switch typed := value.(type) {
	case int:
		count = int64(typed)
	case int8:
		count = int64(typed)
	case int16:
		count = int64(typed)
	case int32:
		count = int64(typed)
	case int64:
		count = typed
	case uint:
		if uint64(typed) > uint64(^uint(0)>>1) {
			return 0, errors.New("rabbitmq retry count overflows int")
		}
		count = int64(typed)
	case uint8:
		count = int64(typed)
	case uint16:
		count = int64(typed)
	case uint32:
		count = int64(typed)
	case uint64:
		if typed > uint64(^uint(0)>>1) {
			return 0, errors.New("rabbitmq retry count overflows int")
		}
		count = int64(typed)
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse rabbitmq retry count: %w", err)
		}
		count = parsed
	default:
		return 0, fmt.Errorf("unsupported rabbitmq retry count type %T", value)
	}
	if count < 0 || count > int64(^uint(0)>>1) {
		return 0, errors.New("rabbitmq retry count is out of range")
	}
	return int(count), nil
}

func cloneHeaders(headers rabbitmq.Table) rabbitmq.Table {
	cloned := make(rabbitmq.Table, len(headers)+2)
	for key, value := range headers {
		cloned[key] = value
	}
	return cloned
}
