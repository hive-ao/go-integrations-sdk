// @author Seok Kyun. Choi.
// @since 2026-08-23
package kafka

import (
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

func TestFetchStartOffset(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		offset  int64
		want    kgo.Offset
		wantErr bool
	}{
		{name: "empty mode defaults to latest", mode: "", want: kgo.NewOffset().AtEnd()},
		{name: "latest", mode: "latest", want: kgo.NewOffset().AtEnd()},
		{name: "earliest", mode: "earliest", want: kgo.NewOffset().AtStart()},
		{name: "offset", mode: "offset", offset: 42, want: kgo.NewOffset().At(42)},
		{name: "unsupported mode", mode: "bogus", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fetchStartOffset(tt.mode, tt.offset)

			if tt.wantErr {
				if err == nil {
					t.Fatal("fetchStartOffset() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("fetchStartOffset() unexpected error: %v", err)
			}
			if got.String() != tt.want.String() {
				t.Errorf("fetchStartOffset() = %s, want %s", got, tt.want)
			}
		})
	}
}
