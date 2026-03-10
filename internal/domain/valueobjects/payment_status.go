package valueobjects

type PaymentStatus string

const (
	PayInitiated  PaymentStatus = "initiated"
	PayPending    PaymentStatus = "pending"
	PayProcessing PaymentStatus = "processing"
	PayCompleted  PaymentStatus = "completed"
	PayFailed     PaymentStatus = "failed"
	PayReversed   PaymentStatus = "reversed"
	PayCancelled  PaymentStatus = "cancelled"
)

func (p PaymentStatus) IsFinal() bool {
	return p == PayCompleted || p == PayFailed || p == PayReversed || p == PayCancelled
}

// CanTransitionTo enforces the valid payment state machine.
func (p PaymentStatus) CanTransitionTo(next PaymentStatus) bool {
	allowed := map[PaymentStatus][]PaymentStatus{
		PayInitiated:  {PayPending, PayFailed, PayCancelled},
		PayPending:    {PayProcessing, PayFailed, PayCancelled},
		PayProcessing: {PayCompleted, PayFailed, PayReversed},
		PayCompleted:  {PayReversed},
	}
	for _, s := range allowed[p] {
		if s == next {
			return true
		}
	}
	return false
}
