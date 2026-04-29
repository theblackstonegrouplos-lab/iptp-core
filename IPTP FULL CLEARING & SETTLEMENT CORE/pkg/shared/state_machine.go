package shared

import "errors"

type State string

const (
	RECEIVED  State = "RECEIVED"
	VALIDATED State = "VALIDATED"
	SETTLED   State = "SETTLED"
	FAILED    State = "FAILED"
)

var ErrInvalidTransition = errors.New("invalid state transition")

// ValidTransitions stores authorized flows across nodes.
var ValidTransitions = map[State]map[State]bool{
	RECEIVED: {
		VALIDATED: true,
		FAILED:    true,
	},
	VALIDATED: {
		SETTLED: true,
		FAILED:  true,
	},
	SETTLED: {}, // Complete 
	FAILED:  {}, // Complete
}

// Transition ensures strict workflow states are obeyed logically.
func Transition(current, next State) (State, error) {
	allowedStates, exists := ValidTransitions[current]
	if !exists {
		return current, ErrInvalidTransition
	}

	if allowedStates[next] {
		return next, nil
	}
	
	return current, ErrInvalidTransition
}
