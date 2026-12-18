package main

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	paseto "aidanwoods.dev/go-paseto/v2"
)

func signToken(t *testing.T, secret paseto.V4AsymmetricSecretKey, footer string) string {
	t.Helper()
	now := time.Now()
	tok := paseto.NewToken()
	tok.SetSubject("user-1")
	tok.SetIssuedAt(now.Add(-30 * time.Second))
	tok.SetNotBefore(now.Add(-30 * time.Second))
	tok.SetExpiration(now.Add(5 * time.Minute))
	if footer != "" {
		tok.SetFooter([]byte(footer))
	}
	return tok.V4Sign(secret, nil)
}

func newTestVerifier(t *testing.T, secret paseto.V4AsymmetricSecretKey) *Verifier {
	t.Helper()
	v, err := newVerifier(secret.Public().ExportHex(), false, "", "", "userId")
	if err != nil {
		t.Fatalf("newVerifier: %v", err)
	}
	return v
}

func TestVerifyTokenReturnsTheFooterPurpose(t *testing.T) {
	secret := paseto.NewV4AsymmetricSecretKey()
	v := newTestVerifier(t, secret)

	cases := map[string]string{
		`{"purpose":"upstream"}`: "upstream",
		`{"purpose":"pat"}`:      "pat",
		"":                       "",
		"not-json":               "",
	}

	for footer, want := range cases {
		user, purpose, err := v.verifyToken(signToken(t, secret, footer))
		if err != nil {
			t.Fatalf("footer %q: %v", footer, err)
		}
		if user != "user-1" {
			t.Errorf("footer %q: user = %q, want user-1", footer, user)
		}
		if purpose != want {
			t.Errorf("footer %q: purpose = %q, want %q", footer, purpose, want)
		}
	}
}

func TestVerifyTokenRejectsARewrittenFooter(t *testing.T) {
	secret := paseto.NewV4AsymmetricSecretKey()
	v := newTestVerifier(t, secret)

	token := signToken(t, secret, `{"purpose":"pat"}`)
	cut := strings.LastIndex(token, ".")
	forged := token[:cut+1] + base64.RawURLEncoding.EncodeToString([]byte(`{"purpose":"upstream"}`))

	if _, _, err := v.verifyToken(forged); err == nil {
		t.Fatal("a token whose footer was rewritten must not verify")
	}
}

func TestVerifyTokenRejectsAnotherKey(t *testing.T) {
	v := newTestVerifier(t, paseto.NewV4AsymmetricSecretKey())

	token := signToken(t, paseto.NewV4AsymmetricSecretKey(), `{"purpose":"upstream"}`)

	if _, _, err := v.verifyToken(token); err == nil {
		t.Fatal("a token signed with another key must not verify")
	}
}
