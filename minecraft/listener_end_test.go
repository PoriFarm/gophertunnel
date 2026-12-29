package minecraft

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Clients that keep being turned away do not keep a Listener from closing.
func TestListenerCloseIsBounded(t *testing.T) {
	l, err := ListenConfig{AuthenticationDisabled: true}.Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.closing.Add(1) // one that never ends
	defer l.closing.Done()
	at := time.Now()
	if err := l.Close(); err != nil {
		t.Error(err)
	}
	if d := time.Since(at); d < disconnectGracePeriod || d > disconnectGracePeriod+3*time.Second {
		t.Errorf("closing took %v", d)
	}
}

// A server started while the service does not answer asks again.
func TestVerifierIsAskedForAgain(t *testing.T) {
	old, wait := obtainVerifier, verifierWait
	defer func() { obtainVerifier, verifierWait = old, wait }()
	verifierWait = time.Millisecond
	n, want := 0, new(oidc.IDTokenVerifier)
	obtainVerifier = func(context.Context) (*oidc.IDTokenVerifier, error) {
		if n++; n < verifierTries {
			return nil, errors.New("away")
		}
		return want, nil
	}
	if v, err := oidcVerifier(nil); v != want || err != nil || n != verifierTries {
		t.Errorf("%v, %v after %d tries", v, err, n)
	}
	n = -verifierTries
	if v, err := oidcVerifier(nil); v != nil || err == nil {
		t.Error("a verifier although the service never answered")
	}
}
