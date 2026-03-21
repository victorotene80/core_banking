package command

type DisbursementWebhookInput struct {
	ProviderCode string
	Payload      []byte
	Signature    string
}