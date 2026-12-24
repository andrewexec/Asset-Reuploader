package assets

import (
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
	"io"
	"net/http"
	"strings"
	"testing"
)

type permissionTransport func(*http.Request) (*http.Response, error)

func (f permissionTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestEmptyErrorsOnFailure(t *testing.T) {
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = permissionTransport(func(r *http.Request) (*http.Response, error) {
		code, body := 500, "{\"errors\":[]}"
		if r.URL.Host == "users.roblox.com" {
			code, body = 200, "{\"id\":1}"
		}
		return &http.Response{StatusCode: code, Status: http.StatusText(code), Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	c, err := roblox.NewClient("WARNING:-DO-NOT-SHARE-THIS.--Sharing-this-will-allow-someone-to-log-in-as-you-and-to-steal-your-ROBUX-and-items.")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewUpdatePermissionsHandler(c, 1, PermissionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = handler(); err == nil {
		t.Fatal("expected failure")
	}
}
