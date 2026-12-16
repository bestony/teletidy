package cleaner

import "testing"

func TestObfuscationRoundTrip(t *testing.T) {
	mask := []byte{0x5a, 0xa5, 0x13, 0x37, 0x9c}
	plain := "0123456789abcdef0123456789abcdef"

	encoded := EncodeObfuscated(plain, mask)
	if len(encoded) != len(plain) {
		t.Fatalf("expected encoded length %d, got %d", len(plain), len(encoded))
	}
	if string(encoded) == plain {
		t.Fatal("expected encoded bytes to differ from plaintext")
	}
	if got := DecodeObfuscated(encoded, mask); got != plain {
		t.Fatalf("DecodeObfuscated = %q, want %q", got, plain)
	}

	if got := DecodeObfuscated(nil, mask); got != "" {
		t.Fatalf("expected empty decode for nil data, got %q", got)
	}
	if got := DecodeObfuscated(encoded, nil); got != "" {
		t.Fatalf("expected empty decode for nil mask, got %q", got)
	}
}

func TestResolveCredentialsPrecedence(t *testing.T) {
	builtin := Credentials{APIID: "10001", APIHash: "builtin_hash"}
	env := Credentials{APIID: "20002", APIHash: "env_hash", Phone: "+10000000001", SessionPath: "/tmp/s.json"}

	// 1. Custom overrides env and builtin.
	got, src := ResolveCredentials(
		Settings{APIID: "30003", APIHash: "custom_hash", Phone: "+19999999999"},
		env,
		builtin,
	)
	if src != CredentialSourceCustom || got.APIID != "30003" || got.APIHash != "custom_hash" || got.Phone != "+19999999999" || got.SessionPath != "/tmp/s.json" {
		t.Fatalf("custom precedence failed: creds=%+v src=%q", got, src)
	}

	// 2. Partial custom does NOT mix with builtin or env.
	got, src = ResolveCredentials(
		Settings{APIID: "30003", Phone: "+19999999999"},
		env,
		builtin,
	)
	if src != CredentialSourceCustom || got.APIID != "30003" || got.APIHash != "" {
		t.Fatalf("partial custom should not mix with fallback: creds=%+v src=%q", got, src)
	}

	// 3. Env overrides builtin when custom is empty.
	got, src = ResolveCredentials(Settings{Phone: "+19999999999"}, env, builtin)
	if src != CredentialSourceEnv || got.APIID != "20002" || got.APIHash != "env_hash" || got.Phone != "+19999999999" {
		t.Fatalf("env precedence failed: creds=%+v src=%q", got, src)
	}

	// 4. Builtin is used when custom and env are empty.
	got, src = ResolveCredentials(Settings{Phone: "+19999999999"}, Credentials{SessionPath: "/tmp/s.json"}, builtin)
	if src != CredentialSourceBuiltin || got.APIID != "10001" || got.APIHash != "builtin_hash" || !got.HasComplete() {
		t.Fatalf("builtin fallback failed: creds=%+v src=%q", got, src)
	}

	// 5. None when nothing is configured.
	got, src = ResolveCredentials(Settings{}, Credentials{}, Credentials{})
	if src != CredentialSourceNone || got.HasAPICredentials() || got.HasComplete() {
		t.Fatalf("empty fallback failed: creds=%+v src=%q", got, src)
	}
}
