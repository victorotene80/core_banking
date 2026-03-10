package request

type CreateReservedAccountRequest struct {
	AccountReference     string   `json:"accountReference"`
	AccountName          string   `json:"accountName"`
	CurrencyCode         string   `json:"currencyCode"`
	ContractCode         string   `json:"contractCode"`
	CustomerEmail        string   `json:"customerEmail"`
	CustomerName         string   `json:"customerName"`
	BVN                  string   `json:"bvn,omitempty"`
	NIN                  string   `json:"nin,omitempty"`
	GetAllAvailableBanks bool     `json:"getAllAvailableBanks"`
	PreferredBanks       []string `json:"preferredBanks,omitempty"`
}
