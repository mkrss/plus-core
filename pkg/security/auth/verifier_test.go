package auth

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/pkg/v2/security"
	cachememory "github.com/mkrss/plus-core/sdk/v2/cache/memory"
)

func newSignedRequest(t *testing.T, body string, timestamp int64, sigOverride string) *ghttp.Request {
	t.Helper()
	req := httptest.NewRequest("POST", "/v1/orders?b=2&a=1", strings.NewReader(body))
	req.RemoteAddr = "192.0.2.10:4321"
	req.Header.Set("X-API-Key", "test-key")
	req.Header.Set("X-Timestamp", security.FormatTimestamp(timestamp))
	signing := security.BuildSigningString(req.Method, req.URL.Path, req.URL.Query(), []byte(body), timestamp)
	sig := security.HMACStrategy{}.Generate(signing, "test-secret")
	if sigOverride != "" {
		sig = sigOverride
	}
	req.Header.Set("X-Signature", sig)
	return &ghttp.Request{Request: req}
}

func newVerifier() *Verifier {
	cacheStore := cachememory.NewMemory()
	return NewVerifier(&Config{Cache: cacheStore, APIKeyHeader: "X-API-Key", SignatureHeader: "X-Signature", TimestampHeader: "X-Timestamp", TraceHeaderKey: "X-Trace-ID", CachePrefix: "auth:test:", SignatureStrategy: security.HMACStrategy{}, GetSecretFunc: func(_ context.Context, key string) (string, error) {
		if key == "test-key" {
			return "test-secret", nil
		}
		return "", ErrInvalidAPIKey
	}, EnableReplayCheck: true, ReplayTTL: time.Minute})
}

func TestVerifierAcceptsValidSignatureAndRestoresBody(t *testing.T) {
	body := "{\"amount\":12}"
	r := newSignedRequest(t, body, time.Now().Unix(), "")
	if err := newVerifier().VerifyRequest(r); err != nil {
		t.Fatalf("VerifyRequest: %v", err)
	}
	got, err := io.ReadAll(r.Body)
	if err != nil || string(got) != body {
		t.Fatalf("body after verification=%q, err=%v", got, err)
	}
}

func TestVerifierRejectsBadSignatureAndReplay(t *testing.T) {
	v := newVerifier()
	ts := time.Now().Unix()
	if err := v.VerifyRequest(newSignedRequest(t, "body", ts, "bad")); err != ErrSignatureMismatch {
		t.Fatalf("bad signature error=%v", err)
	}
	r := newSignedRequest(t, "body", ts, "")
	if err := v.VerifyRequest(r); err != nil {
		t.Fatalf("first request: %v", err)
	}
	if err := v.VerifyRequest(newSignedRequest(t, "body", ts, "")); err != ErrReplayAttack {
		t.Fatalf("replay error=%v", err)
	}
}

func TestVerifierRejectsUnknownAPIKey(t *testing.T) {
	r := newSignedRequest(t, "body", time.Now().Unix(), "")
	r.Header.Set("X-API-Key", "unknown")
	if err := newVerifier().VerifyRequest(r); err != ErrInvalidAPIKey {
		t.Fatalf("unknown key error = %v, want %v", err, ErrInvalidAPIKey)
	}
}

func TestVerifierBansIPAfterRepeatedFailures(t *testing.T) {
	cacheStore := cachememory.NewMemory()
	cfg := &Config{
		Cache: cacheStore, APIKeyHeader: "X-API-Key", SignatureHeader: "X-Signature",
		TimestampHeader: "X-Timestamp", CachePrefix: "auth:ban-test:",
		SignatureStrategy: security.HMACStrategy{}, EnableIPBan: true, BanDuration: time.Minute,
		GetSecretFunc: func(context.Context, string) (string, error) { return "", ErrInvalidAPIKey },
	}
	v := NewVerifier(cfg)
	for n := 0; n < 5; n++ {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "192.0.2.10:4321"
		if err := v.VerifyRequest(&ghttp.Request{Request: r}); err != ErrMissingHeader {
			t.Fatalf("failure %d returned %v, want missing header", n+1, err)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "192.0.2.10:4321"
	if err := v.VerifyRequest(&ghttp.Request{Request: r}); err != ErrIPBanned {
		t.Fatalf("after repeated failures error = %v, want %v", err, ErrIPBanned)
	}
}

func TestVerifierRejectsMissingAndExpiredHeaders(t *testing.T) {
	v := newVerifier()
	r := httptest.NewRequest("GET", "/", nil)
	if err := v.VerifyRequest(&ghttp.Request{Request: r}); err != ErrMissingHeader {
		t.Fatalf("missing headers error=%v", err)
	}
	expired := time.Now().Add(-10 * time.Minute).Unix()
	if err := v.VerifyRequest(newSignedRequest(t, "", expired, "")); err != ErrInvalidTimestamp {
		t.Fatalf("expired timestamp error=%v", err)
	}
}

func TestVerifierRejectsBodyOverLimit(t *testing.T) {
	v := newVerifier()
	body := strings.Repeat("x", maxSignedRequestBody+1)
	r := newSignedRequest(t, body, time.Now().Unix(), "")
	if err := v.VerifyRequest(r); err != ErrInvalidRequestBody {
		t.Fatalf("oversized body error=%v", err)
	}
}
