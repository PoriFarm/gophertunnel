package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

// keyServer serves the public part of a new key, after failing the first requests in the way fail does.
func keyServer(t *testing.T, failures int32, fail func(http.ResponseWriter, *http.Request)) (url, token string, requests *atomic.Int32) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(jose.JSONWebKey{Key: key.Public(), KeyID: "k", Algorithm: "RS256", Use: "sig"})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	_ = json.Unmarshal(b, &fields)
	fields["x5t"] = "0123456789012345678901234567890123456789"
	requests = new(atomic.Int32)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) <= failures {
			fail(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{fields}})
	}))
	t.Cleanup(s.Close)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "k"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signer.Sign([]byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if token, err = signed.CompactSerialize(); err != nil {
		t.Fatal(err)
	}
	return s.URL, token, requests
}

func refuse(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }

func newKeySet(url string) *refreshingKeySet {
	return newRefreshingKeySet(context.Background(), new(AuthorizationEnvironment), url, time.Hour, []string{"RS256"})
}

// TestFirstLoginSurvivesFailedKeyRequest: a request for the keys that fails does not turn the first player away.
func TestFirstLoginSurvivesFailedKeyRequest(t *testing.T) {
	url, token, _ := keyServer(t, keyFetchTries-1, refuse)
	if _, err := newKeySet(url).VerifySignature(context.Background(), token); err != nil {
		t.Fatal(err)
	}
}

// TestPrefetchedKeys: the keys are there before anyone joins, even if the service is away at first.
func TestPrefetchedKeys(t *testing.T) {
	url, token, requests := keyServer(t, 2*keyFetchTries, refuse)
	set := newKeySet(url)
	set.prefetch()
	before := requests.Load()
	if _, err := set.VerifySignature(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	if n := requests.Load(); n != before {
		t.Errorf("a login made %d requests for the keys", n-before)
	}
}

// TestHangingKeyRequest: a request that is never answered is given up for another.
func TestHangingKeyRequest(t *testing.T) {
	url, token, _ := keyServer(t, 1, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	done := make(chan error, 1)
	go func() {
		_, err := newKeySet(url).VerifySignature(context.Background(), token)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * keyFetchTimeout):
		t.Fatal("the login still waits for the request")
	}
}
