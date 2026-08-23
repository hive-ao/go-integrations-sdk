// @author Seok Kyun. Choi.
// @since 2026-08-23
package grafana

import "testing"

func TestMaskContactPointSettings(t *testing.T) {
	settings := map[string]any{
		"url":          "https://hooks.slack.com/services/xxx",
		"apiKey":       "sk-secret",
		"token":        "tok-secret",
		"title":        "alert",
		"disableTitle": false,
	}

	masked := maskContactPointSettings(settings)

	for _, key := range []string{"url", "apiKey", "token"} {
		if masked[key] != "***" {
			t.Errorf("maskContactPointSettings()[%q] = %v, want masked", key, masked[key])
		}
	}
	if masked["title"] != "alert" {
		t.Errorf(`maskContactPointSettings()["title"] = %v, want "alert"`, masked["title"])
	}
	if masked["disableTitle"] != false {
		t.Errorf(`maskContactPointSettings()["disableTitle"] = %v, want false`, masked["disableTitle"])
	}
}
