package shared

import (
	"testing"
)

func TestTransition(t *testing.T) {
	// Valid transitions
	next, err := Transition(RECEIVED, VALIDATED)
	if err != nil || next != VALIDATED {
		t.Errorf("expected valid transition from RECEIVED to VALIDATED")
	}

	next, err = Transition(VALIDATED, SETTLED)
	if err != nil || next != SETTLED {
		t.Errorf("expected valid transition from VALIDATED to SETTLED")
	}

	// Invalid transitions
	_, err = Transition(RECEIVED, SETTLED)
	if err == nil {
		t.Errorf("expected invalid transition from RECEIVED to SETTLED")
	}

	_, err = Transition(FAILED, SETTLED)
	if err == nil {
		t.Errorf("expected invalid transition from FAILED to SETTLED")
	}
}
