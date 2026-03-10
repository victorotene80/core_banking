package request

type CreateTokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	OrgID    string `json:"orgid"`
}