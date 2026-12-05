package tus_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/mkrss/plus-core/pkg/v2/tus"
	"github.com/mkrss/plus-core/pkg/v2/tus/filestore"
)

func TestTusHTTPUploadAuthorizationAndCORS(t *testing.T) {
	storeDir := t.TempDir()
	composer := tus.NewStoreComposer()
	filestore.New(storeDir).UseIn(composer)
	callbackCalled := false
	uploader, err := tus.NewTus(tus.Config{
		StoreComposer: composer, BasePath: "/files", MaxSize: 32,
		AllowedOrigins: []string{"https://allowed.example"},
		PreUploadCreateCallback: func(event tus.HookEvent) error {
			callbackCalled = true
			if event.Upload.Size != 5 {
				return tus.ErrInvalidUploadLength
			}
			return nil
		},
		AuthorizeUpload: func(_ context.Context, _ string, event tus.HookEvent) error {
			if event.HTTPRequest.Header.Get("X-Owner") != "alice" {
				return tus.ErrUploadNotAuthorized
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("tus-test-" + guid.S())
	server.SetAddr("127.0.0.1:0")
	server.Use(uploader.Middleware)
	server.BindHandler("POST:/files", uploader.PostFile)
	server.BindHandler("PATCH:/files/{id}", uploader.PatchFile)
	server.BindHandler("HEAD:/files/{id}", uploader.HeadFile)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	client := &http.Client{Timeout: 5 * time.Second}
	baseURL := "http://" + server.GetListenedAddress()

	preflight, _ := http.NewRequest(http.MethodOptions, baseURL+"/files", nil)
	preflight.Header.Set("Origin", "https://allowed.example")
	res, err := client.Do(preflight)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || res.Header.Get("Access-Control-Allow-Origin") != "https://allowed.example" || !strings.Contains(res.Header.Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatalf("preflight status=%d headers=%v", res.StatusCode, res.Header)
	}
	res.Body.Close()
	deniedOrigin, _ := http.NewRequest(http.MethodOptions, baseURL+"/files", nil)
	deniedOrigin.Header.Set("Origin", "https://evil.example")
	res, err = client.Do(deniedOrigin)
	if err != nil {
		t.Fatal(err)
	}
	if res.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unapproved origin was reflected: %q", res.Header.Get("Access-Control-Allow-Origin"))
	}
	res.Body.Close()

	req, _ := http.NewRequest(http.MethodPost, baseURL+"/files", nil)
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Length", "5")
	req.Header.Set("Upload-Metadata", "filename dGVzdC50eHQ=")
	req.Header.Set("Origin", "https://allowed.example")
	res, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("create status=%d body=%s", res.StatusCode, body)
	}
	location := res.Header.Get("Location")
	if location == "" {
		t.Fatal("successful create omitted Location")
	}
	res.Body.Close()
	if !callbackCalled {
		t.Fatal("pre-create callback was not called")
	}

	patch, _ := http.NewRequest(http.MethodPatch, baseURL+strings.TrimPrefix(location, baseURL), strings.NewReader("hello"))
	patch.Header.Set("Tus-Resumable", "1.0.0")
	patch.Header.Set("Upload-Offset", "0")
	patch.Header.Set("Content-Type", "application/offset+octet-stream")
	res, err = client.Do(patch)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusForbidden {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("unauthorized PATCH status=%d body=%s", res.StatusCode, body)
	}
	res.Body.Close()

	patch, _ = http.NewRequest(http.MethodPatch, baseURL+strings.TrimPrefix(location, baseURL), strings.NewReader("hello"))
	patch.Header.Set("Tus-Resumable", "1.0.0")
	patch.Header.Set("Upload-Offset", "0")
	patch.Header.Set("Content-Type", "application/offset+octet-stream")
	patch.Header.Set("X-Owner", "alice")
	res, err = client.Do(patch)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("authorized PATCH status=%d body=%s", res.StatusCode, body)
	}
	res.Body.Close()

	head, _ := http.NewRequest(http.MethodHead, baseURL+strings.TrimPrefix(location, baseURL), nil)
	head.Header.Set("X-Owner", "alice")
	res, err = client.Do(head)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || res.Header.Get("Upload-Offset") != "5" {
		t.Fatalf("HEAD status=%d offset=%q", res.StatusCode, res.Header.Get("Upload-Offset"))
	}
	res.Body.Close()
}
