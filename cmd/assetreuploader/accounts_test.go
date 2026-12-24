package main

import (
	"errors"
	"github.com/zalando/go-keyring"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestAccountStoreSeparatesProfilesAndRefresh(t *testing.T) {
	keyring.MockInit()
	store := accountStore(t.TempDir())
	alice := accountCredentials{UserID: 1, Cookie: "cookie-a", APIKey: "key-a"}
	bob := accountCredentials{UserID: 2, Cookie: "cookie-b", APIKey: "key-b"}

	for name, creds := range map[string]accountCredentials{"alice": alice, "bob": bob} {
		if err := store.save(name, creds); err != nil {
			t.Fatal(err)
		}
	}
	names, err := store.names()
	if err != nil || !reflect.DeepEqual(names, []string{"alice", "bob"}) {
		t.Fatalf("unexpected profile list: %v (%v)", names, err)
	}
	alice.Cookie = "replacement-cookie"
	if err := store.save("alice", alice); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]accountCredentials{"alice": alice, "bob": bob} {
		if got, err := store.load(name); err != nil || got != want {
			t.Fatalf("wrong credentials for %s: %v", name, err)
		}
		path, err := store.path(name)
		if err != nil {
			t.Fatal(err)
		}
		stat, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && stat.Mode().Perm() != 0600 {
			t.Fatalf("profile file permissions = %v", stat.Mode().Perm())
		}
	}
	if _, err := store.load("missing"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing profile unexpectedly loaded")
	}
	if _, err := store.path("../default"); err == nil {
		t.Fatal("accepted a profile outside the account directory")
	}
}

func TestParseLegacyCookieAndKey(t *testing.T) {
	cookie, key := parseCookieFile("\r\n legacy-cookie \r\napi-key: legacy-key\r\n")
	if cookie != "legacy-cookie" || key != "legacy-key" {
		t.Fatal("legacy credentials no longer parse")
	}
}

func TestLegacyProfileMigratesWithoutPlaintext(t *testing.T) {
	keyring.MockInit()
	store := accountStore(t.TempDir())
	path, _ := store.path("legacy")
	if err := os.WriteFile(path, []byte(`{"userId":1,"cookie":"secret-cookie","apiKey":"secret-key"}`), 0600); err != nil {
		t.Fatal(err)
	}
	creds, err := store.load("legacy")
	if err != nil || creds.Cookie != "secret-cookie" {
		t.Fatal("migration failed", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "secret-cookie") || strings.Contains(string(data), "secret-key") {
		t.Fatal("plaintext remains", err)
	}
}
