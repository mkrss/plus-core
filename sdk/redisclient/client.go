package redisclient

import (
	"crypto/tls"
	"net"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/mkrss/plus-core/sdk/v2/config"
	"github.com/redis/go-redis/v9"
)

const defaultMaxActiveConns = 100

// NewClient creates a Redis client from the shared Redis configuration.
// A non-empty MasterName selects Redis Sentinel failover mode.
func NewClient(cfg *config.RedisOptions) (*redis.Client, error) {
	if err := ValidateConfig(cfg); err != nil {
		return nil, err
	}
	if cfg.Cluster {
		return nil, gerror.New("redis cluster mode is not supported by this client factory")
	}
	if cfg.SlaveOnly {
		return nil, gerror.New("redis read-only mode is not supported by cache and locker clients")
	}

	addresses := splitAddresses(cfg.Address)
	tlsConfig := makeTLSConfig(cfg)

	if masterName := strings.TrimSpace(cfg.MasterName); masterName != "" {
		if err := validateSentinelAddresses(addresses); err != nil {
			return nil, err
		}
		return redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:       masterName,
			SentinelAddrs:    addresses,
			SentinelUsername: cfg.SentinelUser,
			SentinelPassword: cfg.SentinelPass,
			Username:         cfg.User,
			Password:         cfg.Pass,
			DB:               cfg.Db,
			Protocol:         cfg.Protocol,
			DialTimeout:      cfg.DialTimeout,
			ReadTimeout:      cfg.ReadTimeout,
			WriteTimeout:     cfg.WriteTimeout,
			PoolSize:         cfg.PoolSize,
			MinIdleConns:     cfg.MinIdle,
			MaxIdleConns:     cfg.MaxIdle,
			MaxActiveConns:   maxActiveConns(cfg),
			PoolTimeout:      cfg.WaitTimeout,
			ConnMaxIdleTime:  cfg.IdleTimeout,
			ConnMaxLifetime:  cfg.MaxConnLifetime,
			TLSConfig:        tlsConfig,
		}), nil
	}

	if len(addresses) != 1 {
		return nil, gerror.New("multiple redis addresses require Sentinel masterName or cluster mode")
	}
	return redis.NewClient(&redis.Options{
		Network:         "tcp",
		Addr:            addresses[0],
		Username:        cfg.User,
		Password:        cfg.Pass,
		DB:              cfg.Db,
		Protocol:        cfg.Protocol,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdle,
		MaxIdleConns:    cfg.MaxIdle,
		MaxActiveConns:  maxActiveConns(cfg),
		PoolTimeout:     cfg.WaitTimeout,
		ConnMaxIdleTime: cfg.IdleTimeout,
		ConnMaxLifetime: cfg.MaxConnLifetime,
		TLSConfig:       tlsConfig,
	}), nil
}

func maxActiveConns(cfg *config.RedisOptions) int {
	if cfg.MaxActive > 0 {
		return cfg.MaxActive
	}
	return defaultMaxActiveConns
}

// ValidateConfig checks common endpoint and Sentinel settings without creating a client.
func ValidateConfig(cfg *config.RedisOptions) error {
	if cfg == nil {
		return gerror.New("redis configuration is nil")
	}
	if cfg.TLSSkipVerify || (cfg.TLSConfig != nil && cfg.TLSConfig.InsecureSkipVerify) {
		return gerror.New("Redis TLS certificate verification cannot be disabled")
	}
	addresses := splitAddresses(cfg.Address)
	if len(addresses) == 0 {
		return gerror.New("redis address is required")
	}
	if cfg.SlaveOnly {
		return gerror.New("read-only Redis mode is not supported by cache and locker clients")
	}
	if strings.TrimSpace(cfg.MasterName) != "" {
		if cfg.Cluster {
			return gerror.New("redis Sentinel and cluster modes cannot be enabled together")
		}
		return validateSentinelAddresses(addresses)
	}
	return nil
}

func splitAddresses(address string) []string {
	parts := strings.Split(address, ",")
	addresses := make([]string, 0, len(parts))
	for _, part := range parts {
		if address := strings.TrimSpace(part); address != "" {
			addresses = append(addresses, address)
		}
	}
	return addresses
}

func validateSentinelAddresses(addresses []string) error {
	for _, address := range addresses {
		host, port, err := net.SplitHostPort(address)
		if err != nil || host == "" || port == "" {
			return gerror.Newf("invalid redis Sentinel address %q: expected host:port", address)
		}
		portNumber, err := strconv.Atoi(port)
		if err != nil || portNumber < 1 || portNumber > 65535 {
			return gerror.Newf("invalid redis Sentinel address %q: port must be between 1 and 65535", address)
		}
	}
	return nil
}

func makeTLSConfig(cfg *config.RedisOptions) *tls.Config {
	var tlsConfig *tls.Config
	if cfg.TLSConfig != nil {
		tlsConfig = cfg.TLSConfig.Clone()
	}
	if tlsConfig == nil && (cfg.TLS || cfg.TLSSkipVerify) {
		tlsConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	return tlsConfig
}
