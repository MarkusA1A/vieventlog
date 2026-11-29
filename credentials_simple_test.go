//go:build nokeyring

package main

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testEmail  = "owner@example.com"
	testSecret = "env-secret-123"
)

func setupEnvAccount(t *testing.T) (*SimpleStorage, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("VICARE_CONFIG_DIR", dir)
	t.Setenv("VICARE_ACCOUNTS", "")
	t.Setenv("VICARE_EMAIL", testEmail)
	t.Setenv("VICARE_PASSWORD", testSecret)
	return &SimpleStorage{}, filepath.Join(dir, "accounts.json")
}

func storeWith(accounts ...*Account) *AccountStore {
	store := &AccountStore{Accounts: map[string]*Account{}}
	for _, a := range accounts {
		store.Accounts[a.ID] = a
	}
	return store
}

func ownerAccount(password string) *Account {
	return &Account{ID: testEmail, Name: "Owner", Email: testEmail, Password: password, ClientID: "client", Active: true}
}

func mustSave(t *testing.T, s *SimpleStorage, store *AccountStore) {
	t.Helper()
	if err := s.SaveAccounts(store); err != nil {
		t.Fatalf("SaveAccounts: %v", err)
	}
}

func mustLoad(t *testing.T, s *SimpleStorage) *AccountStore {
	t.Helper()
	store, err := s.LoadAccounts()
	if err != nil {
		t.Fatalf("LoadAccounts: %v", err)
	}
	return store
}

func assertFileLacks(t *testing.T, path, secret string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read accounts file: %v", err)
	}
	if strings.Contains(string(data), secret) {
		t.Errorf("accounts file contains %q", secret)
	}
}

func TestSaveOmitsEnvPassword(t *testing.T) {
	s, path := setupEnvAccount(t)
	store := storeWith(ownerAccount(testSecret))

	mustSave(t, s, store)

	assertFileLacks(t, path, testSecret)
	if got := store.Accounts[testEmail].Password; got != testSecret {
		t.Errorf("in-memory password changed to %q", got)
	}
}

func TestSettingsSavesOmitPassword(t *testing.T) {
	s, path := setupEnvAccount(t)

	store := mustLoad(t, s)
	store.AISettings = &AISettings{MCPEnabled: true, MCPToken: "token"}
	mustSave(t, s, store)
	assertFileLacks(t, path, testSecret)

	store = mustLoad(t, s)
	store.EventArchiveSettings = &EventArchiveSettings{Enabled: true, RetentionDays: 3650}
	mustSave(t, s, store)
	assertFileLacks(t, path, testSecret)

	store = mustLoad(t, s)
	store.WeatherSettings = &WeatherSettings{Location: "8010", Country: "AT"}
	mustSave(t, s, store)
	assertFileLacks(t, path, testSecret)

	if got := mustLoad(t, s).Accounts[testEmail].Password; got != testSecret {
		t.Errorf("password after reload = %q, want value from VICARE_PASSWORD", got)
	}
}

func TestSaveMatchesEmailLoosely(t *testing.T) {
	s, path := setupEnvAccount(t)
	account := ownerAccount(testSecret)
	account.Email = " Owner@Example.com "

	mustSave(t, s, storeWith(account))

	assertFileLacks(t, path, testSecret)
}

func TestSaveScrubsStoredPassword(t *testing.T) {
	s, path := setupEnvAccount(t)
	old := `{"accounts":{"owner@example.com":{"id":"owner@example.com","email":"owner@example.com","password":"old-secret","active":true}}}`
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}

	store := mustLoad(t, s)
	if got := store.Accounts[testEmail].Password; got != testSecret {
		t.Errorf("loaded password = %q, want value from VICARE_PASSWORD", got)
	}
	mustSave(t, s, store)

	assertFileLacks(t, path, "old-secret")
	assertFileLacks(t, path, testSecret)
}

func TestLoadUsesChangedEnv(t *testing.T) {
	s, _ := setupEnvAccount(t)
	mustSave(t, s, storeWith(ownerAccount(testSecret)))

	t.Setenv("VICARE_PASSWORD", "new-secret")

	if got := mustLoad(t, s).Accounts[testEmail].Password; got != "new-secret" {
		t.Errorf("loaded password = %q, want new-secret", got)
	}
}

func TestOtherAccountUnchanged(t *testing.T) {
	s, path := setupEnvAccount(t)
	other := &Account{ID: "other@example.com", Email: "other@example.com", Password: "other-secret"}

	mustSave(t, s, storeWith(ownerAccount(testSecret), other))

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "other-secret") {
		t.Error("password of other account missing in file")
	}
	if got := mustLoad(t, s).Accounts[other.ID].Password; got != "other-secret" {
		t.Errorf("other account password = %q", got)
	}
}

func TestNoEnvKeepsBehaviour(t *testing.T) {
	s, path := setupEnvAccount(t)
	t.Setenv("VICARE_PASSWORD", "")

	mustSave(t, s, storeWith(ownerAccount("typed-secret")))

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "typed-secret") {
		t.Error("without VICARE_PASSWORD the password must be stored as before")
	}
	if got := mustLoad(t, s).Accounts[testEmail].Password; got != "typed-secret" {
		t.Errorf("loaded password = %q", got)
	}
}

func TestMissingEnvWarnsOnce(t *testing.T) {
	s, _ := setupEnvAccount(t)
	t.Setenv("VICARE_PASSWORD", "")
	// Unique ID: the warning is emitted once per account and process.
	account := &Account{ID: "warn-once@example.com", Email: "warn-once@example.com"}
	mustSave(t, s, storeWith(account))

	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(previous) })

	mustLoad(t, s)
	store := mustLoad(t, s)

	if got := store.Accounts[account.ID].Password; got != "" {
		t.Errorf("password = %q, want empty", got)
	}
	if n := strings.Count(buf.String(), "VICARE_PASSWORD"); n != 1 {
		t.Errorf("warning count = %d, want 1; log: %s", n, buf.String())
	}
}

type countingTransport struct{ calls int }

func (c *countingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	c.calls++
	return nil, errors.New("no network in tests")
}

func TestLoginWithoutPasswordSendsNothing(t *testing.T) {
	transport := &countingTransport{}
	previous := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = previous })

	_, err := AuthenticateWithViCare(testEmail, "", "client")

	if err == nil || !strings.Contains(err.Error(), "VICARE_PASSWORD") {
		t.Errorf("error = %v, want a hint to VICARE_PASSWORD", err)
	}
	if transport.calls != 0 {
		t.Errorf("requests sent = %d, want 0", transport.calls)
	}
}
