// @author Seok Kyun. Choi.
// @since 2026-08-12
package auth

import "testing"

func TestSanitizeRedirect(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"정상 경로는 그대로 통과", "/deployments/42", "/deployments/42"},
		{"루트는 그대로 통과", "/", "/"},
		{"빈 문자열은 기본값", "", "/"},
		{"슬래시로 시작하지 않으면 기본값", "deployments/42", "/"},
		{"스킴 상대 URL(//host)은 기본값", "//evil.com", "/"},
		{"절대 URL은 기본값", "https://evil.com", "/"},
		{"백슬래시가 섞이면 기본값", "/a\\evil.com", "/"},
		{"개행이 섞이면 기본값", "/a\nSet-Cookie: x=1", "/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeRedirect(tt.in); got != tt.want {
				t.Fatalf("SanitizeRedirect(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
