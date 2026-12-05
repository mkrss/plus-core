package config

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/glog"
)

// ConsulKVBridge 基于HTTP的轻量KV watcher + 配置提供器（JSON）
// 用法：
//   br := NewConsulKVBridge("http://127.0.0.1:8500", "config/app.json", "", 60*time.Second)
//   b.WithConfigProvider(br.Provider).Watchers(br.Watcher)

type ConsulKVBridge struct {
	addr   string
	key    string
	token  string
	wait   time.Duration
	client *http.Client
	// 最新配置缓存（JSON -> map[string]any）
	mu      sync.RWMutex
	lastCfg map[string]any
}

const maxConsulResponseSize = 4 << 20

func NewConsulKVBridge(addr, key, token string, wait time.Duration) *ConsulKVBridge {
	if wait <= 0 {
		wait = 60 * time.Second
	}
	return &ConsulKVBridge{
		addr:  strings.TrimRight(addr, "/"),
		key:   strings.TrimLeft(key, "/"),
		token: token,
		wait:  wait,
		client: &http.Client{
			Timeout: wait + 10*time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Provider 供 Bootstrap.WithConfigProvider 使用
func (c *ConsulKVBridge) Provider(ctx context.Context) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.lastCfg == nil {
		return nil
	}
	copy := make(map[string]any, len(c.lastCfg))
	for key, value := range c.lastCfg {
		copy[key] = cloneConfigValue(value)
	}
	return copy
}

func cloneConfigValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		clone := make(map[string]any, len(typed))
		for key, nested := range typed {
			clone[key] = cloneConfigValue(nested)
		}
		return clone
	case []any:
		clone := make([]any, len(typed))
		for index, nested := range typed {
			clone[index] = cloneConfigValue(nested)
		}
		return clone
	default:
		return value
	}
}

// Watcher 供 Bootstrap.Watchers 使用：监听KV变化并在变化时调用 onChange
func (c *ConsulKVBridge) Watcher(ctx context.Context, onChange func()) error {
	var lastIndex uint64
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		index, cfg, err := c.blockingGet(ctx, lastIndex)
		if err != nil {
			glog.Warningf(ctx, "Consul KV watch failed for %q: %v", c.key, err)
			// 退避后重试
			timer := time.NewTimer(2 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil
			case <-timer.C:
			}
			continue
		}
		if index > lastIndex {
			lastIndex = index
			c.mu.Lock()
			c.lastCfg = cfg
			c.mu.Unlock()
			onChange()
		}
	}
}

func (c *ConsulKVBridge) blockingGet(ctx context.Context, lastIndex uint64) (uint64, map[string]any, error) {
	baseURL, err := url.Parse(c.addr)
	if err != nil || (baseURL.Scheme != "http" && baseURL.Scheme != "https") || baseURL.Host == "" || baseURL.User != nil {
		return 0, nil, errors.New("invalid Consul endpoint")
	}
	q := url.Values{}
	if lastIndex > 0 {
		q.Set("index", strconv.FormatUint(lastIndex, 10))
	}
	q.Set("wait", c.wait.String())
	endpoint := fmt.Sprintf("%s/v1/kv/%s?%s", c.addr, url.PathEscape(c.key), q.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, nil, err
	}
	if c.token != "" {
		req.Header.Set("X-Consul-Token", c.token)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return headerIndex(resp.Header.Get("X-Consul-Index")), nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return 0, nil, fmt.Errorf("Consul KV request returned HTTP %d", resp.StatusCode)
	}
	idx := headerIndex(resp.Header.Get("X-Consul-Index"))
	// Consul KV API返回数组，元素含Value通常为base64
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxConsulResponseSize+1))
	if err != nil {
		return 0, nil, err
	}
	if len(b) > maxConsulResponseSize {
		return 0, nil, errors.New("Consul KV response exceeds size limit")
	}
	// 兼容返回为数组或对象的情况
	var obj any
	if err := json.Unmarshal(b, &obj); err != nil {
		return idx, nil, fmt.Errorf("decode Consul KV response: %w", err)
	}
	switch v := obj.(type) {
	case []any:
		if len(v) == 0 {
			return idx, nil, nil
		}
		m, _ := v[0].(map[string]any)
		if raw, ok := m["Value"].(string); ok && raw != "" {
			if cfg, ok := parseConsulValue(raw); ok {
				return idx, cfg, nil
			}
		}
		if val, ok := m["Value"].(map[string]any); ok {
			return idx, val, nil
		}
		return idx, nil, nil
	case map[string]any:
		return idx, map[string]any{"data": v}, nil
	default:
		return idx, nil, nil
	}
}

// parseConsulValue 同时支持base64编码或明文JSON两种形式
func parseConsulValue(raw string) (map[string]any, bool) {
	// 尝试作为base64解码
	if dec, err := base64.StdEncoding.DecodeString(raw); err == nil {
		var m map[string]any
		if json.Unmarshal(dec, &m) == nil {
			return m, true
		}
	}
	// 尝试作为JSON明文
	var mm map[string]any
	if json.Unmarshal([]byte(raw), &mm) == nil {
		return mm, true
	}
	return nil, false
}

func headerIndex(s string) uint64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseUint(s, 10, 64)
	return v
}
