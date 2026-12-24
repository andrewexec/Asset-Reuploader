package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

func TestSessionSwitchRejectsBusyAndUnknownProfiles(t *testing.T) {
	server := newSessionServer(nil, "Default")
	server.store = accountStore(t.TempDir())
	server.load = func(string) (*roblox.Client, error) { t.Fatal("unexpected authentication"); return nil, nil }
	server.handler.canSwitch = func() bool { return false }
	call := func(body string, header bool) int {
		r := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(body))
		if header {
			r.Header.Set("X-Asset-Reuploader", "1")
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		return w.Code
	}
	if got := call(`{"name":"Default"}`, false); got != 403 {
		t.Fatal(got)
	}
	if got := call(`{"name":"Default"}`, true); got != 409 {
		t.Fatal(got)
	}
	server.handler.canSwitch = func() bool { return true }
	if got := call(`{"name":"missing"}`, true); got != 404 {
		t.Fatal(got)
	}
}
