package cleaner

import "strings"

// CredentialSource describes where the active Telegram API ID and API Hash came from.
const (
	CredentialSourceNone    = "none"
	CredentialSourceBuiltin = "builtin"
	CredentialSourceEnv     = "env"
	CredentialSourceCustom  = "custom"
)

// These byte slices are populated at release build time by the generated
// builtin_credentials_gen.go file (gitignored). In source builds without
// injected release secrets, they remain empty.
var (
	builtinAPIIDMask   []byte
	builtinAPIIDData   []byte
	builtinAPIHashMask []byte
	builtinAPIHashData []byte
)

// EncodeObfuscated XOR-encodes plain bytes against mask.
// Returns nil when plain or mask is empty.
func EncodeObfuscated(plain string, mask []byte) []byte {
	if plain == "" || len(mask) == 0 {
		return nil
	}
	src := []byte(plain)
	out := make([]byte, len(src))
	for i, b := range src {
		out[i] = b ^ mask[i%len(mask)]
	}
	return out
}

// DecodeObfuscated decodes bytes produced by EncodeObfuscated.
// Returns "" when data or mask is empty.
func DecodeObfuscated(data, mask []byte) string {
	if len(data) == 0 || len(mask) == 0 {
		return ""
	}
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ mask[i%len(mask)]
	}
	return strings.TrimSpace(string(out))
}

// BuiltinCredentials returns the release-injected Telegram API credentials, if present.
// If either API ID or API Hash is missing, both are returned empty.
func BuiltinCredentials() Credentials {
	apiID := DecodeObfuscated(builtinAPIIDData, builtinAPIIDMask)
	apiHash := DecodeObfuscated(builtinAPIHashData, builtinAPIHashMask)
	if apiID == "" || apiHash == "" {
		return Credentials{}
	}
	return Credentials{
		APIID:   apiID,
		APIHash: apiHash,
	}
}

// HasBuiltinCredentials reports whether release-injected Telegram API credentials are available.
func HasBuiltinCredentials() bool {
	return BuiltinCredentials().HasAPICredentials()
}

// ResolveCredentials computes the effective Telegram credentials and their API credential source
// using the precedence: custom user settings > env/.env fallback > built-in release defaults.
//
// If the user sets only one of custom API ID or API Hash, the partial custom value is preserved
// rather than mixing it with env or built-in credentials.
func ResolveCredentials(custom Settings, envFallback Credentials, builtin Credentials) (Credentials, string) {
	c := custom.Normalized()
	out := Credentials{
		Phone:       strings.TrimSpace(envFallback.Phone),
		SessionPath: strings.TrimSpace(envFallback.SessionPath),
	}
	if c.Phone != "" {
		out.Phone = c.Phone
	}

	envID := strings.TrimSpace(envFallback.APIID)
	envHash := strings.TrimSpace(envFallback.APIHash)
	builtinID := strings.TrimSpace(builtin.APIID)
	builtinHash := strings.TrimSpace(builtin.APIHash)

	switch {
	case c.APIID != "" || c.APIHash != "":
		out.APIID = c.APIID
		out.APIHash = c.APIHash
		return out, CredentialSourceCustom
	case envID != "" || envHash != "":
		out.APIID = envID
		out.APIHash = envHash
		return out, CredentialSourceEnv
	case builtinID != "" && builtinHash != "":
		out.APIID = builtinID
		out.APIHash = builtinHash
		return out, CredentialSourceBuiltin
	default:
		return out, CredentialSourceNone
	}
}
