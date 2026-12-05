package redisclient

import (
	"crypto/tls"
	"testing"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/mkrss/plus-core/sdk/v2/config"
)

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  *config.RedisOptions
		wantErr bool
	}{
		{name: "nil config", config: nil, wantErr: true},
		{name: "missing address", config: &config.RedisOptions{}, wantErr: true},
		{name: "single endpoint", config: &config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1:6379"}}},
		{name: "sentinel endpoints", config: &config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1:26379,[::1]:26379", MasterName: "main"}}},
		{name: "sentinel missing port", config: &config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1", MasterName: "main"}}, wantErr: true},
		{name: "sentinel invalid port", config: &config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1:70000", MasterName: "main"}}, wantErr: true},
		{name: "sentinel and cluster", config: &config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1:26379", MasterName: "main", Cluster: true}}, wantErr: true},
		{name: "read only client", config: &config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1:6379", SlaveOnly: true}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewClientRejectsMultipleDirectAddresses(t *testing.T) {
	_, err := NewClient(&config.RedisOptions{Config: gredis.Config{Address: "127.0.0.1:6379,127.0.0.1:6380"}})
	if err == nil {
		t.Fatal("NewClient() accepted multiple direct addresses without Sentinel or cluster mode")
	}
}

func TestNewClientUsesConfigurableActiveConnectionCap(t *testing.T) {
	tests := []struct {
		name       string
		maxActive  int
		wantActive int
	}{
		{name: "default cap", wantActive: defaultMaxActiveConns},
		{name: "configured cap", maxActive: 23, wantActive: 23},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(&config.RedisOptions{Config: gredis.Config{
				Address:    "127.0.0.1:6379",
				MaxActive:  tt.maxActive,
				MasterName: "",
			}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = client.Close() }()
			if got := client.Options().MaxActiveConns; got != tt.wantActive {
				t.Fatalf("MaxActiveConns = %d, want %d", got, tt.wantActive)
			}
		})
	}
}

func TestMakeTLSConfig(t *testing.T) {
	t.Run("TLS enabled defaults to TLS 1.2", func(t *testing.T) {
		got := makeTLSConfig(&config.RedisOptions{Config: gredis.Config{TLS: true}})
		if got == nil || got.MinVersion != tls.VersionTLS12 {
			t.Fatalf("makeTLSConfig() = %#v; want TLS 1.2 minimum", got)
		}
	})

	t.Run("custom config is cloned", func(t *testing.T) {
		original := &tls.Config{MinVersion: tls.VersionTLS13}
		got := makeTLSConfig(&config.RedisOptions{Config: gredis.Config{TLSConfig: original}})
		if got == original {
			t.Fatal("makeTLSConfig() returned the caller-owned config instead of a clone")
		}
		if got.MinVersion != tls.VersionTLS13 {
			t.Fatalf("cloned TLS minimum = %d; want TLS 1.3", got.MinVersion)
		}
	})

}

func TestValidateConfigRejectsInsecureTLS(t *testing.T) {
	for _, cfg := range []*config.RedisOptions{
		{Config: gredis.Config{Address: "127.0.0.1:6379", TLSSkipVerify: true}},
		{Config: gredis.Config{Address: "127.0.0.1:6379", TLSConfig: &tls.Config{InsecureSkipVerify: true}}},
	} {
		if err := ValidateConfig(cfg); err == nil {
			t.Fatal("ValidateConfig() accepted TLS with certificate verification disabled")
		}
	}
}
