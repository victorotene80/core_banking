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

func (p PaymentStatus) CanTransitionTo(next PaymentStatus) bool {
	allowed := map[PaymentStatus][]PaymentStatus{
		PayInitiated:  {PayPending, PayFailed, PayCancelled},
		PayPending:    {PayProcessing, PayCompleted, PayFailed, PayCancelled},
		PayProcessing: {PayCompleted, PayFailed, PayReversed},
		PayCompleted:  {PayReversed},
		///PayFailed, PayCancelled, PayReversed are terminal — no outbound edges.
	}
	for _, s := range allowed[p] {
		if s == next {
			return true
		}
	}
	return false
}
