package domain

import "fmt"

// ──────────────────────────────────────────────────────────
// Charge Status Transitions (Finite State Machine)
// ──────────────────────────────────────────────────────────

// validTransitions defines the allowed forward-only transitions.
var validTransitions = map[ChargeStatus][]ChargeStatus{
	ChargeStatusPending:   {ChargeStatusDetected, ChargeStatusExpired},
	ChargeStatusDetected:  {ChargeStatusConfirmed, ChargeStatusUnderpaid, ChargeStatusOverpaid},
	ChargeStatusConfirmed: {ChargeStatusPaid},
	ChargeStatusExpired:   {ChargeStatusLatePayment},
	// Terminal states: PAID, UNDERPAID, OVERPAID, LATE_PAYMENT have no further transitions.
}

// CanTransition checks whether a charge can move from `from` to `to`.
func CanTransition(from, to ChargeStatus) bool {
	allowed, ok := validTransitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// ValidateTransition returns an error if the transition is not allowed.
func ValidateTransition(from, to ChargeStatus) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, from, to)
	}
	return nil
}
