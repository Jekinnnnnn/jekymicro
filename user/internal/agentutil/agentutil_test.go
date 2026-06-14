package agentutil

import (
	"testing"

	"github.com/jekymicro/jekymicro/user/internal/testutil"
	"github.com/jekymicro/jekymicro/user/session"
)

func TestAsDefaultSession_WithDefaultSession(t *testing.T) {
	ds := session.New(testutil.NewMockConn())
	got, ok := AsDefaultSession(ds)
	if !ok {
		t.Fatal("expected *DefaultSession to be recognized")
	}
	if got != ds {
		t.Fatal("expected the same *DefaultSession pointer")
	}
}

func TestAsDefaultSession_WithFakeSession(t *testing.T) {
	_, ok := AsDefaultSession(testutil.NewFakeSession())
	if ok {
		t.Fatal("expected fakeSession not to be *DefaultSession")
	}
}

func TestTypedStringHelpers(t *testing.T) {
	a := testutil.NewFakeSession()
	if GetString(a, "k") != "" {
		t.Fatal("expected empty string for missing key")
	}
	SetString(a, "k", "hello")
	if GetString(a, "k") != "hello" {
		t.Fatalf("expected 'hello', got %q", GetString(a, "k"))
	}
}

func TestTypedIntHelpers(t *testing.T) {
	a := testutil.NewFakeSession()
	if GetInt(a, "k") != 0 {
		t.Fatal("expected 0 for missing key")
	}
	SetInt(a, "k", 42)
	if GetInt(a, "k") != 42 {
		t.Fatalf("expected 42, got %d", GetInt(a, "k"))
	}
}

func TestTypedBytesHelpers(t *testing.T) {
	a := testutil.NewFakeSession()
	if GetBytes(a, "k") != nil {
		t.Fatal("expected nil for missing key")
	}
	SetBytes(a, "k", []byte("payload"))
	if string(GetBytes(a, "k")) != "payload" {
		t.Fatalf("expected payload, got %q", GetBytes(a, "k"))
	}
}

func TestTypedBoolHelpers(t *testing.T) {
	a := testutil.NewFakeSession()
	if GetBool(a, "k") {
		t.Fatal("expected false for missing key")
	}
	SetBool(a, "k", true)
	if !GetBool(a, "k") {
		t.Fatal("expected true")
	}
}
