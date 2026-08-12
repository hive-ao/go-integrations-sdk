// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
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

		tampered := signed[:len(signed)-1] + flipLastChar(signed)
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

// flipLastChar returns a single replacement character for the last byte of
// signed, guaranteed to differ from it, so the caller can corrupt a JWT's
// signature deterministically.
func flipLastChar(signed string) string {
	last := signed[len(signed)-1]
	if last == 'A' {
		return "B"
	}
	return "A"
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
