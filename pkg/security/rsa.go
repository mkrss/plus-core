package security

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/url"
	"strings"
)

const (
	CryptoRSAName   = "rsa"
	RsaPublicKeyTpl = `-----BEGIN PUBLIC KEY-----
%s
-----END PUBLIC KEY-----`
	RsaPrivateKeyTpl = `-----BEGIN RSA PRIVATE KEY-----
%s
-----END RSA PRIVATE KEY-----`
)

type RsaCipher struct {
	PubKey             string
	PriKey             string
	PublicKey          *rsa.PublicKey
	PrivateKey         *rsa.PrivateKey
	allowLegacyDecrypt bool
}

type RsaCipherConfig struct {
	PublicKey  string `yaml:"publicKey" json:"publicKey"`
	PrivateKey string `yaml:"privateKey" json:"privateKey"`
}

type RsaCiphersConfig struct {
	Client RsaCipherConfig `yaml:"client" json:"client"`
	Server RsaCipherConfig `yaml:"server" json:"server"`
}

func NewRsaCipher(pubKey, priKey string) (*RsaCipher, error) {
	return newRsaCipher(pubKey, priKey, false)
}

// NewRsaCipherWithLegacyCompatibility enables PKCS#1 v1.5 decryption for
// controlled migration of existing ciphertext. New encryption always uses OAEP.
func NewRsaCipherWithLegacyCompatibility(pubKey, priKey string) (*RsaCipher, error) {
	return newRsaCipher(pubKey, priKey, true)
}

func newRsaCipher(pubKey, priKey string, allowLegacy bool) (*RsaCipher, error) {
	c := &RsaCipher{
		PubKey:             fmt.Sprintf(RsaPublicKeyTpl, pubKey),
		PriKey:             fmt.Sprintf(RsaPrivateKeyTpl, priKey),
		allowLegacyDecrypt: allowLegacy,
	}
	// PublicKey
	block, _ := pem.Decode([]byte(c.PubKey))
	if block == nil {
		return nil, fmt.Errorf("rsa: invalid public key PEM")
	}
	publicKeyInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	c.PublicKey, _ = publicKeyInterface.(*rsa.PublicKey)
	if c.PublicKey == nil {
		return nil, fmt.Errorf("rsa: public key is not an RSA key")
	}
	if c.PublicKey.N.BitLen() < 2048 && !allowLegacy {
		return nil, fmt.Errorf("rsa: public key must be at least 2048 bits")
	}
	// PrivateKey
	block, _ = pem.Decode([]byte(c.PriKey))
	if block == nil {
		return nil, fmt.Errorf("rsa: invalid private key PEM")
	}
	c.PrivateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	if c.PrivateKey.N.BitLen() < 2048 && !allowLegacy {
		return nil, fmt.Errorf("rsa: private key must be at least 2048 bits")
	}
	return c, nil
}

func (a *RsaCipher) String() string {
	return CryptoRSAName
}

func split(buf []byte, lim int) [][]byte {
	//glog.Debug(context.Background(), "长度:", len(buf))
	var chunk []byte
	chunks := make([][]byte, 0, len(buf)/lim+1)
	for len(buf) >= lim {
		chunk, buf = buf[:lim], buf[lim:]
		chunks = append(chunks, chunk)
	}
	if len(buf) > 0 {
		chunks = append(chunks, buf[:])
	}
	return chunks
}

func (a *RsaCipher) Encrypt(plainText string) (cryptText string, err error) {
	maxEncryptBlockLen := ((a.PublicKey.N.BitLen() + 7) >> 3) - 2*sha256.Size - 2
	if maxEncryptBlockLen <= 0 {
		return "", fmt.Errorf("rsa: key is too small for OAEP with SHA-256")
	}
	chunks := split([]byte(a.EncodeURIComponent(plainText)), maxEncryptBlockLen)
	buffer := bytes.NewBufferString("")
	for _, chunk := range chunks {
		byteCode, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, a.PublicKey, chunk, nil)
		if err != nil {
			return "", err
		}
		buffer.Write(byteCode)
	}

	return "rsa2:" + base64.StdEncoding.EncodeToString(buffer.Bytes()), nil
}

func (a *RsaCipher) Decrypt(cryptText string) (plainText []byte, err error) {
	//maxDecryptBlockLen := privateKey.N.BitLen() / 8
	maxDecryptBlockLen := (a.PrivateKey.N.BitLen() + 7) >> 3
	useOAEP := strings.HasPrefix(cryptText, "rsa2:")
	if useOAEP {
		cryptText = strings.TrimPrefix(cryptText, "rsa2:")
	} else if !a.allowLegacyDecrypt {
		return []byte{}, fmt.Errorf("rsa: legacy ciphertext is disabled")
	}
	decodeString, err := base64.StdEncoding.DecodeString(cryptText)
	if err != nil {
		return []byte{}, err
	}
	chunks := split(decodeString, maxDecryptBlockLen)
	buffer := bytes.NewBufferString("")
	for _, chunk := range chunks {
		var decrypted []byte
		if useOAEP {
			decrypted, err = rsa.DecryptOAEP(sha256.New(), rand.Reader, a.PrivateKey, chunk, nil)
		} else {
			decrypted, err = rsa.DecryptPKCS1v15(rand.Reader, a.PrivateKey, chunk)
		}
		if err != nil {
			return []byte{}, err
		}
		buffer.Write(decrypted)
	}
	str := a.DecodeURIComponent(string(buffer.Bytes()))
	return []byte(str), err
}

func (a *RsaCipher) EncodeURIComponent(str string) string {
	r := url.QueryEscape(str)
	//r = strings.Replace(r, "+", "%20", -1)
	return r
}

func (a *RsaCipher) DecodeURIComponent(str string) string {
	r, err := url.QueryUnescape(str)
	if err != nil {
		return str
	}
	return r
}
