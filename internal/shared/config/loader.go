package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func Load() (*Config, error) {
	fincra, err := loadFincra()
	if err != nil {
		return nil, err
	}

	database, err := loadDatabase()
	if err != nil {
		return nil, err
	}

	nimc, err := loadNIMC()
	if err != nil {
		return nil, err
	}

	monnify, err := loadMonnify()
	if err != nil {
		return nil, err
	}

	exchangerate, err := loadExchangeRate()
	if err != nil {
		return nil, err
	}

	return &Config{
		Fincra:       fincra,
		NIMC:         nimc,
		Monnify:      monnify,
		ExchangeRate: exchangerate,
		Database:     database,
	}, nil
}

func loadExchangeRate() (ExchangeRateConfig, error) {

	baseUrl, err := getString("EXCHANGE_RATE_BASE_URL")
	if err != nil {
		return ExchangeRateConfig{}, err
	}

	apiKey, err := getString("EXCHANGE_RATE_API_KEY")
	if err != nil {
		return ExchangeRateConfig{}, err
	}

	return ExchangeRateConfig{
		BaseURL: baseUrl,
		APIKey:  apiKey,
	}, nil
}

func loadMonnify() (MonnifyConfig, error) {
	baseURL, err := getString("MONNIFY_BASE_URL")
	if err != nil {
		return MonnifyConfig{}, err
	}

	apiKey, err := getString("MONNIFY_API_KEY")
	if err != nil {
		return MonnifyConfig{}, err
	}

	secretKey, err := getString("MONNIFY_SECRET_KEY")
	if err != nil {
		return MonnifyConfig{}, err
	}

	contractCode, err := getString("MONNIFY_CONTRACT_CODE")
	if err != nil {
		return MonnifyConfig{}, err
	}

	walletAccountNumber, err := getString("MONNIFY_WALLET_ACCOUNT_NUMBER")
	if err != nil {
		return MonnifyConfig{}, err
	}

	return MonnifyConfig{
		BaseURL:                  baseURL,
		APIKey:                   apiKey,
		SecretKey:                secretKey,
		ContractCode:             contractCode,
		WalletAccountNumber:      walletAccountNumber,
		WebhookSecret:            getStringOrDefault("MONNIFY_WEBHOOK_SECRET", ""),
		TokenCacheKey:            getStringOrDefault("MONNIFY_TOKEN_CACHE_KEY", "monnify:token"),
		TokenRefreshSkewSecs:     getIntOrDefault("MONNIFY_TOKEN_REFRESH_SKEW_SECS", 60),
		LoginEndpoint:            getStringOrDefault("MONNIFY_LOGIN_ENDPOINT", "/api/v1/auth/login"),
		ReservedAccountsEndpoint: getStringOrDefault("MONNIFY_RESERVED_ACCOUNTS_ENDPOINT", "/api/v2/bank-transfer/reserved-accounts"),
		SingleTransferEndpoint:   getStringOrDefault("MONNIFY_SINGLE_TRANSFER_ENDPOINT", "/api/v2/disbursements/single"),
		ValidateAccountEndpoint:  getStringOrDefault("MONNIFY_VALIDATE_ACCOUNT_ENDPOINT", "/api/v1/disbursements/account/validate"),
		TransferStatusEndpoint:   getStringOrDefault("MONNIFY_TRANSFER_STATUS_ENDPOINT", "/api/v2/disbursements/single/summary"),
	}, nil
}

func loadNIMC() (NIMCConfig, error) {
	baseURL, err := getString("NIMC_BASE_URL")
	if err != nil {
		return NIMCConfig{}, err
	}

	username, err := getString("NIMC_USERNAME")
	if err != nil {
		return NIMCConfig{}, err
	}

	password, err := getString("NIMC_PASSWORD")
	if err != nil {
		return NIMCConfig{}, err
	}

	orgID, err := getString("NIMC_ORG_ID")
	if err != nil {
		return NIMCConfig{}, err
	}

	return NIMCConfig{
		BaseURL:              baseURL,
		Username:             username,
		Password:             password,
		OrgID:                orgID,
		CreateTokenEndpoint:  getStringOrDefault("NIMC_CREATE_TOKEN_ENDPOINT", "/createToken"),
		SearchByNINEndpoint:  getStringOrDefault("NIMC_SEARCH_BY_NIN_ENDPOINT", "/searchByNIN"),
		TokenCacheKey:        getStringOrDefault("NIMC_TOKEN_CACHE_KEY", "nimc:token"),
		TokenRefreshSkewSecs: getIntOrDefault("NIMC_TOKEN_REFRESH_SKEW_SECS", 60),
	}, nil
}

func loadDatabase() (DatabaseConfig, error) {
	host, err := getString("DB_HOST")
	if err != nil {
		return DatabaseConfig{}, err
	}

	port, err := getInt("DB_PORT")
	if err != nil {
		return DatabaseConfig{}, err
	}

	user, err := getString("DB_USER")
	if err != nil {
		return DatabaseConfig{}, err
	}

	password, err := getString("DB_PASSWORD")
	if err != nil {
		return DatabaseConfig{}, err
	}

	name, err := getString("DB_NAME")
	if err != nil {
		return DatabaseConfig{}, err
	}

	return DatabaseConfig{
		Host:         host,
		Port:         port,
		User:         user,
		Password:     password,
		Name:         name,
		SSLMode:      getStringOrDefault("DB_SSLMODE", "disable"),
		MaxOpenConns: getIntOrDefault("DB_MAX_OPEN", 10),
		MaxIdleConns: getIntOrDefault("DB_MAX_IDLE", 5),
		MaxLifetime:  getIntOrDefault("DB_MAX_LIFETIME", 300),
	}, nil
}

func loadFincra() (FincraConfig, error) {
	baseURL, err := getString("FINCRA_BASE_URL")
	if err != nil {
		return FincraConfig{}, err
	}

	apiKey, err := getString("FINCRA_APIKEY")
	if err != nil {
		return FincraConfig{}, err
	}

	bvnVerificationEndpoint, err := getString("BVN_VERIFICATION")
	if err != nil {
		return FincraConfig{}, err
	}

	businessID, err := getString("FINCRA_BUSINESS_ID")
	if err != nil {
		return FincraConfig{}, err
	}

	return FincraConfig{
		BaseURL:                 baseURL,
		APIKey:                  apiKey,
		BVNVerificationEndpoint: bvnVerificationEndpoint,
		BusinessID:              businessID,
	}, nil
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getDurationOrDefault(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func getString(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}

func getStringOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getInt(key string) (int, error) {
	v, err := getString(key)
	if err != nil {
		return 0, err
	}

	i, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}

	return i, nil
}

func getIntOrDefault(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
