package request

type BVNVerificationRequest struct {
	BVN      string `json:"bvn"`
	Business string `json:"business"`
}