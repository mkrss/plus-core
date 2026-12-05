package middleware

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
)

type failingCrypto struct{}

func (failingCrypto) String() string                   { return "failing" }
func (failingCrypto) Encrypt(s string) (string, error) { return s, nil }
func (failingCrypto) Decrypt(string) ([]byte, error)   { return nil, io.ErrUnexpectedEOF }

func TestDecryptRequestHTTPErrorResponses(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cipher interface {
			String() string
			Encrypt(string) (string, error)
			Decrypt(string) ([]byte, error)
		}
		body string
		want int
	}{
		{"nil cipher", nil, "payload", http.StatusInternalServerError},
		{"invalid cipher", failingCrypto{}, "broken", http.StatusBadRequest},
		{"oversized body", testCrypto{}, strings.Repeat("x", maxEncryptedRequestBody+1), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := ghttp.GetServer("crypto-http-" + tc.name + time.Now().Format("150405.000000000"))
			server.SetAddr("127.0.0.1:0")
			server.BindHandler("POST:/decrypt", func(r *ghttp.Request) { Crypto(tc.cipher).DecryptRequest(r); r.Response.Write("continued") })
			if err := server.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = server.Shutdown() })
			res, err := http.Post("http://"+server.GetListenedAddress()+"/decrypt", "text/plain", strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != tc.want {
				body, _ := io.ReadAll(res.Body)
				t.Fatalf("status=%d body=%q, want %d", res.StatusCode, body, tc.want)
			}
		})
	}
}
