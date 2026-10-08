// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTCodec_Decode(t *testing.T) {
	secret := []byte("test-secret")
	codec := newJWTCodec(secret)

	t.Run("유효한 세션은 그대로 디코딩된다", func(t *testing.T) {
		claims := NewSessionClaims("sub-1", "a@frefins.com", "A", "http://pic", "frefins.com")
		signed, err := codec.Encode(claims)
		if err != nil {
			t.Fatalf("Encode() error = %v", err)
		}

		got, err := codec.Decode(signed)
		if err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if got.Email != claims.Email {
			t.Fatalf("Email = %q, want %q", got.Email, claims.Email)
		}
	})

	t.Run("만료된 세션은 거부된다", func(t *testing.T) {
		now := time.Now()
		expired := SessionClaims{
			Email: "a@frefins.com",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    sessionIssuer,
				Audience:  jwt.ClaimStrings{sessionAudience},
				IssuedAt:  jwt.NewNumericDate(now.Add(-40 * 24 * time.Hour)),
				ExpiresAt: jwt.NewNumericDate(now.Add(-10 * 24 * time.Hour)),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, expired)
		signed, err := token.SignedString(secret)
		if err != nil {
			t.Fatalf("SignedString() error = %v", err)
		}

		if _, err := codec.Decode(signed); err == nil {
			t.Fatal("만료된 세션이 거부되지 않았다")
		}
	})

	t.Run("서명이 위조된 세션은 거부된다", func(t *testing.T) {
		claims := NewSessionClaims("sub-1", "a@frefins.com", "A", "", "frefins.com")
		signed, err := codec.Encode(claims)
		if err != nil {
			t.Fatalf("Encode() error = %v", err)
		}

		tampered := corruptSignature(signed)
		if _, err := codec.Decode(tampered); err == nil {
			t.Fatal("위조된 세션이 거부되지 않았다")
		}
	})

	t.Run("다른 비밀키로 서명된 세션은 거부된다", func(t *testing.T) {
		other := newJWTCodec([]byte("other-secret"))
		claims := NewSessionClaims("sub-1", "a@frefins.com", "A", "", "frefins.com")
		signed, err := other.Encode(claims)
		if err != nil {
			t.Fatalf("Encode() error = %v", err)
		}

		if _, err := codec.Decode(signed); err == nil {
			t.Fatal("다른 비밀키로 서명된 세션이 거부되지 않았다")
		}
	})
}

// corruptSignature replaces one character in the middle of signed's signature
// segment, guaranteed to differ from the original. The last base64url
// character of an HS256 signature is avoided on purpose: its low 2 bits are
// padding, so changing only those leaves the decoded signature bytes intact
// and the token would still verify.
func corruptSignature(signed string) string {
	i := strings.LastIndex(signed, ".") + 1 + (len(signed)-strings.LastIndex(signed, ".")-1)/2
	repl := byte('A')
	if signed[i] == 'A' {
		repl = 'B'
	}
	return signed[:i] + string(repl) + signed[i+1:]
}

func TestNeedsRenewal(t *testing.T) {
	tests := []struct {
		name      string
		remaining time.Duration
		want      bool
	}{
		{"경계 안쪽(잔여 15일 미만)이면 갱신 필요", 15*24*time.Hour - time.Hour, true},
		{"경계 바깥쪽(잔여 15일 이상)이면 갱신 불필요", 15*24*time.Hour + time.Hour, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := &SessionClaims{
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(tt.remaining)),
				},
			}
			if got := NeedsRenewal(claims); got != tt.want {
				t.Fatalf("NeedsRenewal() = %v, want %v", got, tt.want)
			}
		})
	}
}
