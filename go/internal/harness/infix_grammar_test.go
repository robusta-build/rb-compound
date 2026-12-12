package harness

import "testing"

func TestEveryKeyReaderReadsAnInfixWithUnderscoresLikeOneWithout(t *testing.T) {
	for _, infix := range []string{"AGENTLEVELS", "AGENT_LEVELS", "A_B_C_D_EFGHI"} {
		t.Run(infix, func(t *testing.T) {
			ac := "AC-" + infix + "-1"
			if got := acKey.FindString("lost " + ac + " here"); got != ac {
				t.Errorf("acKey read %q", got)
			}
			fix := "FIX-" + infix + "-1"
			if m := fixHead.FindStringSubmatch("## " + fix + " title"); m == nil || m[1] != fix {
				t.Errorf("fixHead read %v", m)
			}
			if m := submittedFix.FindStringSubmatch("submitted with fix " + fix); m == nil || m[1] != fix {
				t.Errorf("submittedFix read %v", m)
			}
			for _, kind := range []string{"OQ", "Gap"} {
				key := kind + "-" + infix + "-2"
				entries := parseEntries("- " + key + ": a question?")
				if len(entries) != 1 || entries[0].key != key {
					t.Errorf("entryHead read %+v", entries)
				}
			}
		})
	}
}

func TestAKeyWithADashInItsInfixIsNotOneKey(t *testing.T) {
	if got := acKey.FindString("AC-AGENT-LEVELS-1"); got == "AC-AGENT-LEVELS-1" {
		t.Errorf("acKey read %q", got)
	}
}
