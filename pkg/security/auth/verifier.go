package auth

import (
	"bytes"
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/mkrss/plus-core/core/v2/cache"
	"github.com/mkrss/plus-core/core/v2/logger"
	"github.com/mkrss/plus-core/pkg/v2/security"
	"io"
	"net"
	"time"
)

type Verifier struct {
	config   *Config
	cache    cache.ICache
	logger   logger.ILogger
	traceKey string
	strategy security.SignatureStrategy
}

const maxSignedRequestBody = 1 << 20

func NewVerifier(config *Config) *Verifier {
	if config == nil {
		return &Verifier{}
	}
	return &Verifier{
		config:   config,
		cache:    config.Cache,
		logger:   config.Logger,
		traceKey: config.TraceHeaderKey,
		strategy: config.SignatureStrategy,
	}
}

func (v *Verifier) VerifyRequest(r *ghttp.Request) error {
	if v == nil || v.config == nil || r == nil || v.strategy == nil || v.config.GetSecretFunc == nil {
		return ErrInvalidVerifierConfig
	}
	key := r.Header.Get(v.config.APIKeyHeader)
	sig := r.Header.Get(v.config.SignatureHeader)
	tsStr := r.Header.Get(v.config.TimestampHeader)
	traceID := r.Header.Get(v.traceKey)
	clientIP := r.RemoteAddr
	if host, _, err := net.SplitHostPort(clientIP); err == nil {
		clientIP = host
	}
	ctx := r.GetCtx()

	if v.config.EnableIPBan && v.isBanned(ctx, clientIP) {
		v.log(ctx, "ip banned", traceID)
		return ErrIPBanned
	}

	if key == "" || sig == "" || tsStr == "" {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "missing headers", traceID)
		return ErrMissingHeader
	}

	ts, err := security.ParseTimestamp(tsStr)
	if err != nil || !security.IsTimestampValid(ts) {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "invalid timestamp", traceID)
		return ErrInvalidTimestamp
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxSignedRequestBody+1))
	if err != nil || len(body) > maxSignedRequestBody {
		return ErrInvalidRequestBody
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	secret, err := v.getSecretFromKey(ctx, key)
	if err != nil {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "invalid apiKey", traceID)
		return ErrInvalidAPIKey
	}

	signingString := security.BuildSigningString(r.Method, r.URL.Path, r.URL.Query(), body, ts)
	//v.Debug(ctx, "signingString:", signingString)
	//v.Debug(ctx, "secret:", secret)
	//v.Debug(ctx, "sig:", sig)
	if !v.strategy.Verify(signingString, secret, sig) {
		if v.config.EnableIPBan {
			v.trackFailure(ctx, clientIP)
		}
		v.log(ctx, "signature mismatch", traceID)
		return ErrSignatureMismatch
	}

	if v.config.EnableReplayCheck && v.isReplay(ctx, sig) {
		v.log(ctx, "replay attack or replay store unavailable", traceID)
		return ErrReplayAttack
	}

	return nil
}

func (v *Verifier) getSecretFromKey(ctx context.Context, apiKey string) (string, error) {
	if v.config == nil || v.config.GetSecretFunc == nil {
		return "", ErrInvalidAPIKey
	}
	secret, err := v.config.GetSecretFunc(ctx, apiKey)
	if err != nil {
		return "", err
	}
	if secret != "" {
		return secret, nil
	}
	return "", ErrInvalidAPIKey
}

func (v *Verifier) Debug(ctx context.Context, key string, val ...interface{}) {
	if v.logger != nil {
		v.logger.Debugf(ctx, "auth debug [%s] val=%s", key, val)
	}
}

func (v *Verifier) log(ctx context.Context, reason, traceID string) {
	if v.logger != nil {
		v.logger.Debugf(ctx, "auth failed [%s] traceID=%s", reason, traceID)
	}
}

func (v *Verifier) isReplay(ctx context.Context, sig string) bool {
	key := v.config.CachePrefix + "sig:" + sig
	if v.cache == nil || v.config.ReplayTTL <= 0 {
		return true
	}
	store, ok := v.cache.(interface {
		SetIfNotExist(context.Context, string, interface{}, time.Duration) (bool, error)
	})
	if !ok {
		return true
	}
	claimed, err := store.SetIfNotExist(ctx, key, 1, v.config.ReplayTTL)
	return err != nil || !claimed
}

func (v *Verifier) trackFailure(ctx context.Context, ip string) {
	key := v.config.CachePrefix + "ban:" + ip

	if v.cache == nil {
		return
	}
	store, ok := v.cache.(interface {
		SetIfNotExist(context.Context, string, interface{}, time.Duration) (bool, error)
	})
	if !ok {
		return
	}
	_, _ = store.SetIfNotExist(ctx, key, 0, v.banCounterTTL())
	failures, err := v.cache.Increase(ctx, key)
	if err != nil {
		return
	}
	if failures == 1 {
		_ = v.cache.Expire(ctx, key, v.banCounterTTL())
	}
	if failures >= 5 && v.config.BanDuration > 0 {
		seconds := v.config.BanDuration / time.Second
		if v.config.BanDuration%time.Second != 0 {
			seconds++
		}
		_ = v.cache.Set(ctx, key+":block", 1, int(seconds))
	}
}

func (v *Verifier) isBanned(ctx context.Context, ip string) bool {
	if v.cache == nil {
		return true
	}
	key := v.config.CachePrefix + "ban:" + ip + ":block"
	store, ok := v.cache.(interface {
		SetIfNotExist(context.Context, string, interface{}, time.Duration) (bool, error)
	})
	if !ok {
		return true
	}
	if _, err := store.SetIfNotExist(ctx, key, 0, v.banCounterTTL()); err != nil {
		return true
	}
	val, err := v.cache.Get(ctx, key)
	if err != nil {
		return true
	}
	return val != nil && val.String() == "1"
}

func (v *Verifier) banCounterTTL() time.Duration {
	if v.config.BanExpire > 0 {
		return v.config.BanExpire
	}
	return 5 * time.Minute
}
