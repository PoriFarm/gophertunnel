package minecraft_test

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
)

type joinFailure struct {
	name  string
	cause error
}

// listenForFailures listens with cfg and returns the joins that are reported to have failed.
func listenForFailures(t *testing.T, cfg minecraft.ListenConfig) (*minecraft.Listener, chan joinFailure) {
	failures := make(chan joinFailure, 4)
	cfg.AuthenticationDisabled = true
	cfg.JoinFailed = func(_ net.Addr, name string, cause error) { failures <- joinFailure{name, cause} }
	l, err := cfg.Listen("raknet", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l, failures
}

func join(l *minecraft.Listener, name string) (*minecraft.Conn, error) {
	return minecraft.Dialer{IdentityData: login.IdentityData{DisplayName: name}}.DialTimeout("raknet", l.Addr().String(), 10*time.Second)
}

// TestRefusedJoinIsReported: a join that ends before Accept returns it is reported with who it was and why.
func TestRefusedJoinIsReported(t *testing.T) {
	l, failures := listenForFailures(t, minecraft.ListenConfig{
		Allow: func(net.Addr, login.IdentityData, login.ClientData) (string, bool) { return "not you", false },
	})
	_, err := join(l, "Refused")
	if why := minecraft.DisconnectError(""); !errors.As(err, &why) || why != "not you" {
		t.Errorf("the player was told %v", err)
	}
	select {
	case f := <-failures:
		if f.name != "Refused" || f.cause == nil || !strings.Contains(f.cause.Error(), "not you") {
			t.Errorf("reported %q, %v", f.name, f.cause)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the refused join was not reported")
	}
}

// TestInvalidLoginIsToldSo: a player whose login does not hold is told so, rather than losing the connection
// without a word, and it is reported.
func TestInvalidLoginIsToldSo(t *testing.T) {
	l, failures := listenForFailures(t, minecraft.ListenConfig{})
	_, err := join(l, "§")
	t.Log(err)
	if why := minecraft.DisconnectError(""); !errors.As(err, &why) {
		t.Errorf("the player was told %v", err)
	}
	select {
	case f := <-failures:
		t.Log(f)
	case <-time.After(10 * time.Second):
		t.Fatal("the invalid login was not reported")
	}
}

// TestJoinIsNotReported: a join that Accept returned did not fail, however it ends.
func TestJoinIsNotReported(t *testing.T) {
	l, failures := listenForFailures(t, minecraft.ListenConfig{})
	go func() {
		if s, err := l.Accept(); err == nil {
			_ = s.(*minecraft.Conn).StartGame(minecraft.GameData{})
		}
	}()
	c, err := join(l, "Welcome")
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	select {
	case f := <-failures:
		t.Errorf("reported %q, %v", f.name, f.cause)
	case <-time.After(time.Second):
	}
}
