package config

type Config struct {
	Fincra       FincraConfig
	NIMC         NIMCConfig
	Monnify      MonnifyConfig
	ExchangeRate ExchangeRateConfig
	Database     DatabaseConfig
}

type FincraConfig struct {
	BaseURL                 string
	APIKey                  string
	BVNVerificationEndpoint string
	BusinessID              string
}

type NIMCConfig struct {
	BaseURL              string
	Username             string
	Password             string
	OrgID                string
	CreateTokenEndpoint  string
	SearchByNINEndpoint  string
	TokenCacheKey        string
	TokenRefreshSkewSecs int
}

type MonnifyConfig struct {
	APIKey                   string
	SecretKey                string
	ContractCode             string
	WalletAccountNumber      string
	BaseURL                  string
	WebhookSecret            string
	TokenCacheKey            string
	TokenRefreshSkewSecs     int
	LoginEndpoint            string
	ReservedAccountsEndpoint string
	SingleTransferEndpoint   string
	ValidateAccountEndpoint  string
	TransferStatusEndpoint   string
	WalletBalanceEndpoint    string
}

type ExchangeRateConfig struct {
	BaseURL string
	APIKey  string
}

type DatabaseConfig struct {
	Host         string
	Port         int
	User         string
	Password     string
	Name         string
	SSLMode      string
	MaxOpenConns int
	MaxIdleConns int
	MaxLifetime  int
}
