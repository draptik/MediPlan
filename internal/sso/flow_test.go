package sso

import "testing"

func TestFlow_SurvivesEncoding(t *testing.T) {
	flow := NewFlow()

	got, err := ParseFlow(flow.Encode())
	if err != nil {
		t.Fatalf("ParseFlow: %v", err)
	}

	if got != flow {
		t.Errorf("got %+v, want %+v", got, flow)
	}
}

func TestNewFlow_IsDifferentEachTime(t *testing.T) {
	a, b := NewFlow(), NewFlow()

	if a.State == b.State || a.Nonce == b.Nonce || a.Verifier == b.Verifier {
		t.Errorf("flows share a value: %+v and %+v", a, b)
	}
}

func TestParseFlow_RejectsMalformed(t *testing.T) {
	for _, s := range []string{"", "a", "a.b", "a.b.c.d", ".b.c", "a..c", "a.b."} {
		if _, err := ParseFlow(s); err == nil {
			t.Errorf("ParseFlow(%q): expected an error", s)
		}
	}
}
