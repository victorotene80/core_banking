package request

type SearchByNINRequest struct {
	Token string `json:"token"`
	NIN   string `json:"nin"`
}