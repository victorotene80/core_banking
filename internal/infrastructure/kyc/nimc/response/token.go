package response

type CreateTokenResponse struct {
	Return TokenObject `json:"return"`
}

type TokenObject struct {
	LoginObject LoginObject `json:"loginObject"`
	LoginString string      `json:"loginString"`
}

type LoginObject struct {
	TokenStringx string       `json:"tokenStringx"`
	Timestamp    int64        `json:"timestamp"`
	Token        string       `json:"token"`
	LMessage     LoginMessage `json:"lMessage"`
}

type LoginMessage struct {
	Authenticated            bool   `json:"authenticated"`
	ExpireTime               int64  `json:"expireTime"`
	LoginExpiryTimeInMinutes int    `json:"loginExpiryTimeInMinutes"`
	Message                  string `json:"message"`
	OrgID                    string `json:"orgid"`
	OrgName                  string `json:"orgname"`
	UserID                   string `json:"userid"`
	Username                 string `json:"username"`
}