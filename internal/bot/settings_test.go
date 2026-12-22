package bot

import "testing"

func TestParseReminderTime(t *testing.T) {
	for input, want := range map[string]string{"off": "", "Off": "", "08:00": "08:00"} {
		if got, ok := parseReminderTime(input); !ok || got != want {
			t.Errorf("parseReminderTime(%q) = %q, %v", input, got, ok)
		}
	}
	for _, input := range []string{"", "25:00", "later"} {
		if _, ok := parseReminderTime(input); ok {
			t.Errorf("accepted %q", input)
		}
	}
}
