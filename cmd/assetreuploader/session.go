package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"sync"

	"github.com/kartFr/Asset-Reuploader/internal/app/assets"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
)

var assetsHandler handlerFactory = assets.NewReuploadHandlerWithType

// managedMux exposes whether replacing the current session would interrupt delivery.
type managedMux struct {
	http.Handler
	canSwitch func() bool
}

type sessionServer struct {
	mu      sync.RWMutex
	handler *managedMux
	profile string
	store   accountStore
	load    func(string) (*roblox.Client, error)
}

func loadSessionProfile(name string) (*roblox.Client, error) {
	store := accountStore(accountDir)
	var creds accountCredentials
	var path string
	var err error
	if name == "Default" {
		path = filepath.Join(accountDir, "default-session.enc.json")
		creds, err = loadSealed(path)
	} else {
		creds, err = store.load(name)
		if err == nil {
			path, err = store.path(name)
		}
	}
	if err != nil {
		return nil, err
	}
	if creds.UserID <= 0 || creds.Cookie == "" || creds.APIKey == "" {
		return nil, errors.New("incomplete profile")
	}
	client, err := roblox.NewClientForUser(creds.Cookie, creds.UserID)
	if err != nil {
		return nil, err
	}
	client.ConfigureSession(creds.APIKey, func(cookie string) error {
		creds.Cookie = cookie
		return saveSealed(path, creds)
	})
	return client, nil
}

func newSessionServer(c *roblox.Client, profile string) *sessionServer {
	return &sessionServer{handler: newMux(c, assetsHandler), profile: profile, store: accountStore(accountDir), load: loadSessionProfile}
}

func (s *sessionServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/accounts" {
		if r.Method == http.MethodGet {
			s.mu.RLock()
			defer s.mu.RUnlock()
			names, err := s.store.names()
			if err != nil {
				http.Error(w, "Cannot list profiles", 500)
				return
			}
			writeJSON(w, struct {
				Current string   `json:"current"`
				Names   []string `json:"names"`
			}{s.profile, append([]string{"Default"}, names...)})
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Asset-Reuploader") != "1" {
			http.Error(w, "Forbidden", 403)
			return
		}
		var input struct {
			Name string `json:"name"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
			http.Error(w, "Invalid profile", 400)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.handler.canSwitch() {
			http.Error(w, "Finish or cancel the active upload first", 409)
			return
		}
		if input.Name == s.profile {
			writeJSON(w, map[string]string{"profile": s.profile})
			return
		}
		names, err := s.store.names()
		if err != nil {
			http.Error(w, "Cannot list profiles", 500)
			return
		}
		valid := input.Name == "Default"
		for _, name := range names {
			if name == input.Name {
				valid = true
			}
		}
		if !valid {
			http.Error(w, "Unknown profile", 404)
			return
		}
		client, err := s.load(input.Name)
		if err != nil {
			http.Error(w, "Could not authenticate the selected profile. Check it in the companion console.", 502)
			return
		}
		s.handler = newMux(client, assetsHandler)
		s.profile = input.Name
		writeJSON(w, map[string]string{"profile": s.profile})
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.handler.ServeHTTP(w, r)
}
