package middleware

import (
	"bytes"
	"encoding/json"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/mkrss/plus-core/pkg/v2/response"
	"github.com/mkrss/plus-core/pkg/v2/security"
	"io"
	"net/http"
)

const maxEncryptedRequestBody = 1 << 20

type crypto struct {
	Cipher security.Crypto
}

func Crypto(cipher security.Crypto) *crypto {
	return &crypto{Cipher: cipher}
}

// DecryptRequest 解密请求数据
func (c *crypto) DecryptRequest(r *ghttp.Request) {
	ctx := r.GetCtx()
	if c.Cipher == nil {
		r.Response.WriteStatus(http.StatusInternalServerError, "encryption is not configured")
		r.Exit()
		return
	}
	buf, err := io.ReadAll(io.LimitReader(r.Request.Body, maxEncryptedRequestBody+1))
	if err != nil || len(buf) > maxEncryptedRequestBody {
		r.Response.WriteStatus(http.StatusBadRequest, "invalid encrypted payload")
		r.Exit()
		return
	}
	ciphertext := string(buf)
	//glog.Debug(ctx, "raw request:", ciphertext)
	decrypt, err := c.Cipher.Decrypt(ciphertext)
	if err != nil {
		glog.Warning(ctx, "request payload decryption failed")
		r.Response.WriteStatus(http.StatusBadRequest, "invalid encrypted payload")
		r.Exit()
		return
	}
	r.Request.Body = io.NopCloser(bytes.NewReader(decrypt))
	r.Request.ContentLength = int64(len(decrypt))
}

// EncryptResponse 加密响应数据
func (c *crypto) EncryptResponse(r *ghttp.Request) {
	ctx := r.GetCtx()
	bf := r.Response.Buffer()
	//glog.Debug(ctx, "raw Response body:", bf)
	// decode json response
	res := response.JsonRes{}
	err := json.Unmarshal(bf, &res)
	if err != nil {
		glog.Errorf(ctx, `json Unmarshal error: %+v`, err)
	}
	str := gconv.String(res.Data)
	encryptData, err := c.Cipher.Encrypt(str)
	if err != nil {
		glog.Warningf(ctx, `RsaEncrypt error: %+v`, err)
	} else {
		res.Data = encryptData
		//glog.Debug(ctx, "aes.Encrypt Response body:", encryptData)
	}
	// Override response body
	r.Response.SetBuffer([]byte(gconv.String(res)))
}
