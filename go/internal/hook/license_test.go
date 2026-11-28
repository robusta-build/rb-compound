package hook

import "testing"

func TestReadLicenseVectors(t *testing.T) {
	cases := []struct {
		raw    string
		kind   string
		reason string
	}{
		{"RBC-12345-ABCDE-6789Z-T", "valid", ""},
		{"rbc 12345 abcde 6789z t", "valid", ""},
		{"RBC–12345—ABCDE‐6789Z‑T", "valid", ""},
		{"RBC 12345 ABCDE 6789Z T", "valid", ""},
		{"\uFEFFRBC-12345-ABCDE-6789Z-T", "valid", ""},
		{"RBC-00000-00000-00000-0", "valid", ""},
		{"RBC-1234-5ABCDE-6789Z-T", "valid", ""},
		{"RBC-12345-ABCDE-6789Z-U", "refused", "check"},
		{"RBX-12345-ABCDE-6789Z-T", "refused", "prefix"},
		{"RBC-1234-ABCDE-6789Z-T", "refused", "length"},
		{"RBC-12345-ABCDE-6789-T", "refused", "length"},
		{"RBC-12345-ABCDE-6789*-T", "refused", "character"},
		{"", "absent", ""},
		{"  \t ", "absent", ""},
		{" - - ", "absent", ""},
	}
	for _, c := range cases {
		got := readLicense(c.raw)
		if got.kind != c.kind || got.reason != c.reason {
			t.Errorf("%q: got %+v, want %s %s", c.raw, got, c.kind, c.reason)
		}
	}
}

func TestReminderTexts(t *testing.T) {
	if got := reminderText(licenseState{kind: "absent"}); got != absentMsg {
		t.Errorf("got %q", got)
	}
	words := map[string]string{
		"prefix":    "it does not start with RBC",
		"length":    "wrong number of characters",
		"character": "a character outside 0-9 and A-Z",
		"check":     "wrong check character",
	}
	for reason, w := range words {
		want := "rb-compound: the configured license number is refused (" + w + "). This is the free version, for noncommercial use. Commercial license: https://robusta.build"
		if got := reminderText(licenseState{kind: "refused", reason: reason}); got != want {
			t.Errorf("%s: got %q", reason, got)
		}
	}
}

func TestInteractive(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want bool
	}{
		{nil, true},
		{map[string]string{"CLAUDE_CODE_ENTRYPOINT": "cli"}, true},
		{map[string]string{"CLAUDE_CODE_ENTRYPOINT": "claude-vscode"}, true},
		{map[string]string{"CLAUDE_CODE_ENTRYPOINT": "sdk-cli"}, false},
		{map[string]string{"CLAUDE_CODE_ENTRYPOINT": "sdk-ts"}, false},
		{map[string]string{"CI": "true"}, false},
		{map[string]string{"CI": "1"}, false},
		{map[string]string{"CI": ""}, false},
		{map[string]string{"CI": "0"}, true},
		{map[string]string{"CI": "false"}, true},
		{map[string]string{"CI": "FALSE"}, true},
	}
	for _, c := range cases {
		if got := interactive(envOf(c.env)); got != c.want {
			t.Errorf("%v: got %v", c.env, got)
		}
	}
}

func TestARefusedTextNeverEchoesTheNumber(t *testing.T) {
	raw := "rbc-12345-abcde-6789z-u"
	text := reminderText(readLicense(raw))
	for _, secret := range []string{raw, "RBC12345ABCDE6789ZU", "12345ABCDE6789Z", "12345", "ABCDE"} {
		if contains(text, secret) {
			t.Errorf("text holds %q", secret)
		}
	}
}

func contains(s, sub string) bool { return len(sub) > 0 && indexOf(s, sub) >= 0 }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
