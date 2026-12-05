package middleware

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
)

type testCrypto struct{}

func (testCrypto) String() string                       { return "test" }
func (testCrypto) Encrypt(plain string) (string, error) { return "encrypted:" + plain, nil }
func (testCrypto) Decrypt(cipher string) ([]byte, error) {
	return []byte(strings.TrimPrefix(cipher, "encrypted:")), nil
}

func TestDecryptRequestRestoresPlaintextBodyAndLength(t *testing.T) {
	request := httptest.NewRequest("POST", "/", strings.NewReader("encrypted:hello"))
	r := &ghttp.Request{Request: request}
	Crypto(testCrypto{}).DecryptRequest(r)
	got, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("body=%q, want hello", got)
	}
	if r.ContentLength != int64(len("hello")) {
		t.Fatalf("content length=%d", r.ContentLength)
	}
}
