// @author Seok Kyun. Choi.
// @since 2026-07-10
package grafana

import "testing"

func TestParseWebhook_Valid(t *testing.T) {
	payload := `{
		"receiver": "dooray-channel",
		"status": "firing",
		"orgId": 1,
		"groupKey": "{}/{alertname=\"HighErrorRate\"}",
		"alerts": [
			{
				"status": "firing",
				"labels": {"alertname": "HighErrorRate", "severity": "critical"},
				"annotations": {"summary": "에러율 급증"},
				"startsAt": "2026-07-10T09:00:00Z",
				"endsAt": "0001-01-01T00:00:00Z",
				"fingerprint": "abc123"
			}
		]
	}`

	wh, err := ParseWebhook([]byte(payload))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if wh.Status != "firing" || wh.OrgID != 1 || wh.Receiver != "dooray-channel" {
		t.Errorf("webhook fields mismatch: %+v", wh)
	}
	if len(wh.Alerts) != 1 || wh.Alerts[0].Fingerprint != "abc123" {
		t.Errorf("alerts mismatch: %+v", wh.Alerts)
	}
	if wh.Alerts[0].Labels["alertname"] != "HighErrorRate" {
		t.Errorf("labels mismatch: %+v", wh.Alerts[0].Labels)
	}
}

func TestParseWebhook_InvalidJSON(t *testing.T) {
	_, err := ParseWebhook([]byte("not json"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestParseWebhook_InvalidShape(t *testing.T) {
	cases := []struct {
		name    string
		payload string
	}{
		{
			name:    "unknown status",
			payload: `{"status": "unknown", "alerts": [{"status": "firing"}]}`,
		},
		{
			name:    "empty alerts",
			payload: `{"status": "firing", "alerts": []}`,
		},
		{
			name:    "missing alerts",
			payload: `{"status": "resolved"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseWebhook([]byte(tc.payload))
			if err == nil {
				t.Fatalf("ParseWebhook(%q): expected error, got nil", tc.name)
			}
		})
	}
}
