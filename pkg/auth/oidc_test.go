// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import (
	"errors"
	"testing"
)

func TestValidateIDClaims(t *testing.T) {
	tests := []struct {
		name    string
		claims  *IDClaims
		wantErr error
	}{
		{
			name:    "허용된 도메인, 인증된 이메일이면 통과",
			claims:  &IDClaims{HD: "frefins.com", EmailVerified: true},
			wantErr: nil,
		},
		{
			name:    "hd 클레임이 다르면 거부",
			claims:  &IDClaims{HD: "gmail.com", EmailVerified: true},
			wantErr: ErrWrongDomain,
		},
		{
			name:    "email_verified가 false면 거부",
			claims:  &IDClaims{HD: "frefins.com", EmailVerified: false},
			wantErr: ErrEmailNotVerified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateIDClaims(tt.claims, "frefins.com")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("validateIDClaims() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
