package ide

import (
	"errors"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
	"io"
	"net/http"
	"strings"
	"testing"
)

type creationTransport func(*http.Request) (*http.Response, error)

func (f creationTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestUncertainCreationDoesNotRetry(t *testing.T) {
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = creationTransport(func(r *http.Request) (*http.Response, error) {
		body := "{\"done\":true}"
		if r.URL.Host == "users.roblox.com" {
			body = "{\"id\":1}"
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	c, err := roblox.NewClient("WARNING:-DO-NOT-SHARE-THIS.--Sharing-this-will-allow-someone-to-log-in-as-you-and-to-steal-your-ROBUX-and-items.")
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", "https://apis.roblox.com/assets/v1/assets", nil)
	_, err = executeCreateAsset(c, req, errors.New("token"), errors.New("login"))
	if !errors.Is(err, ErrCreationUncertain) {
		t.Fatalf("expected uncertain outcome, got %v", err)
	}
}
