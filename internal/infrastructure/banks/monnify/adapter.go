package monnify

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"

	"github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/banks/monnify/request"
	"github.com/victorotene80/core_banking/internal/infrastructure/banks/monnify/response"
	infhttp "github.com/victorotene80/core_banking/internal/infrastructure/http"
	"github.com/victorotene80/core_banking/internal/shared/config"
)

type Adapter struct {
	cfg        config.MonnifyConfig
	httpClient *infhttp.Client
	cache      contracts.Cache[string, CachedToken]
}

func New(
	client *infhttp.Client,
	cfg config.MonnifyConfig,
	cache contracts.Cache[string, CachedToken],
) *Adapter {
	return &Adapter{
		cfg:        cfg,
		httpClient: client,
		cache:      cache,
	}
}

func (a *Adapter) bearerToken(ctx context.Context) (string, error) {
	return a.getBearerToken(ctx)
}

func (a *Adapter) authHeader(ctx context.Context) (map[string]string, error) {
	tok, err := a.bearerToken(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"Authorization": "Bearer " + tok,
	}, nil
}

func (a *Adapter) CreateVirtualAccount(
	ctx context.Context,
	in contracts.CreateVirtualAccountInput,
) (*contracts.VirtualAccountResponse, error) {
	headers, err := a.authHeader(ctx)
	if err != nil {
		return nil, fmt.Errorf("monnify CreateVirtualAccount: auth: %w", err)
	}

	body := request.CreateReservedAccountRequest{
		AccountReference:     in.AccountReference,
		AccountName:          in.AccountName,
		CurrencyCode:         in.Currency.String(),
		ContractCode:         a.cfg.ContractCode,
		CustomerEmail:        in.CustomerEmail,
		CustomerName:         in.CustomerName,
		BVN:                  in.BVN,
		GetAllAvailableBanks: true,
	}

	var resp response.CreateReservedAccountResponse
	if err := a.httpClient.Post(ctx, infhttp.Request{
		BaseURL:  a.cfg.BaseURL,
		Endpoint: a.cfg.ReservedAccountsEndpoint,
		Headers:  headers,
		Body:     body,
	}, &resp); err != nil {
		return nil, fmt.Errorf("monnify CreateVirtualAccount: http: %w", err)
	}

	if !resp.RequestSuccessful {
		return nil, fmt.Errorf(
			"monnify CreateVirtualAccount: provider error [%s]: %s",
			resp.ResponseCode, resp.ResponseMessage,
		)
	}

	accounts := make([]contracts.VirtualAccountDetail, 0, len(resp.ResponseBody.Accounts))
	for _, acc := range resp.ResponseBody.Accounts {
		accounts = append(accounts, contracts.VirtualAccountDetail{
			AccountNumber: acc.AccountNumber,
			AccountName:   acc.AccountName,
			BankCode:      acc.BankCode,
			BankName:      acc.BankName,
		})
	}

	return &contracts.VirtualAccountResponse{
		AccountReference: resp.ResponseBody.AccountReference,
		Accounts:         accounts,
	}, nil
}

func (a *Adapter) VerifyAccountName(
	ctx context.Context,
	accountNumber, bankCode string,
) (string, error) {
	headers, err := a.authHeader(ctx)
	if err != nil {
		return "", fmt.Errorf("monnify VerifyAccountName: auth: %w", err)
	}

	var resp response.ValidateAccountResponse
	if err := a.httpClient.Get(ctx, infhttp.GetRequest{
		BaseURL:  a.cfg.BaseURL,
		Endpoint: a.cfg.ValidateAccountEndpoint,
		Query: map[string]string{
			"accountNumber": accountNumber,
			"bankCode":      bankCode,
		},
		Headers: headers,
	}, &resp); err != nil {
		return "", fmt.Errorf("monnify VerifyAccountName: http: %w", err)
	}

	if !resp.RequestSuccessful {
		return "", fmt.Errorf(
			"monnify VerifyAccountName: provider error [%s]: %s",
			resp.ResponseCode, resp.ResponseMessage,
		)
	}

	return resp.ResponseBody.AccountName, nil
}

func (a *Adapter) InitiateTransfer(
	ctx context.Context,
	in contracts.BankTransferInput,
) (*contracts.BankTransferResponse, error) {
	headers, err := a.authHeader(ctx)
	if err != nil {
		return nil, fmt.Errorf("monnify InitiateTransfer: auth: %w", err)
	}

	amountMajor := float64(in.AmountMinor) / 100.0

	body := request.InitiateTransferRequest{
		Amount:                   amountMajor,
		Reference:                in.Reference,
		Narration:                in.Narration,
		DestinationBankCode:      in.DestinationBankCode,
		DestinationAccountNumber: in.DestinationAccountNumber,
		DestinationAccountName:   in.DestinationAccountName,
		Currency:                 in.Currency.String(),
		SourceAccountNumber:      a.cfg.WalletAccountNumber,
		Async:                    true,
	}

	var resp response.InitiateTransferResponse
	if err := a.httpClient.Post(ctx, infhttp.Request{
		BaseURL:  a.cfg.BaseURL,
		Endpoint: a.cfg.SingleTransferEndpoint,
		Headers:  headers,
		Body:     body,
	}, &resp); err != nil {
		return nil, fmt.Errorf("monnify InitiateTransfer: http: %w", err)
	}

	if !resp.RequestSuccessful {
		return nil, fmt.Errorf(
			"monnify InitiateTransfer: provider error [%s]: %s",
			resp.ResponseCode, resp.ResponseMessage,
		)
	}

	return &contracts.BankTransferResponse{
		ProviderReference: resp.ResponseBody.Reference,
		Status:            normaliseMonnifyStatus(resp.ResponseBody.Status),
		FeeMinor:          int64(resp.ResponseBody.TotalFee * 100),
	}, nil
}

func (a *Adapter) GetTransferStatus(
	ctx context.Context,
	paymentReference string,
) (*contracts.BankTransferStatus, error) {
	headers, err := a.authHeader(ctx)
	if err != nil {
		return nil, fmt.Errorf("monnify GetTransferStatus: auth: %w", err)
	}

	var resp response.InitiateTransferResponse
	if err := a.httpClient.Get(ctx, infhttp.GetRequest{
		BaseURL:  a.cfg.BaseURL,
		Endpoint: a.cfg.TransferStatusEndpoint,
		Query:    map[string]string{"reference": paymentReference},
		Headers:  headers,
	}, &resp); err != nil {
		return nil, fmt.Errorf("monnify GetTransferStatus: http: %w", err)
	}

	if !resp.RequestSuccessful {
		return nil, fmt.Errorf(
			"monnify GetTransferStatus: provider error [%s]: %s",
			resp.ResponseCode, resp.ResponseMessage,
		)
	}

	return &contracts.BankTransferStatus{
		Reference: resp.ResponseBody.Reference,
		Status:    normaliseMonnifyStatus(resp.ResponseBody.Status),
		Comment:   resp.ResponseBody.Comment,
	}, nil
}

func (a *Adapter) ParseDisbursementWebhook(
	payload []byte,
	signature string,
) (*contracts.DisbursementWebhookResult, error) {
	if err := a.verifyWebhookSignature(payload, signature); err != nil {
		return nil, err
	}

	var wh response.DisbursementWebhookPayload
	if err := infhttp.UnmarshalJSON(payload, &wh); err != nil {
		return nil, fmt.Errorf("monnify webhook: unmarshal: %w", err)
	}

	currency, err := vo.NewCurrencyCode(wh.EventData.Currency)
	if err != nil {
		return nil, fmt.Errorf("monnify webhook: invalid currency %q: %w", wh.EventData.Currency, err)
	}

	return &contracts.DisbursementWebhookResult{
		EventType:   wh.EventType,
		Reference:   wh.EventData.Reference,
		ProviderRef: wh.EventData.TransactionReference,
		Status:      normaliseMonnifyStatus(wh.EventData.Status),
		AmountMinor: int64(wh.EventData.Amount * 100),
		FeeMinor:    int64(wh.EventData.Fee * 100),
		Currency:    currency,
		Comment:     wh.EventData.Narration,
	}, nil
}

func (a *Adapter) verifyWebhookSignature(payload []byte, signature string) error {
	if a.cfg.WebhookSecret == "" {
		return nil
	}

	mac := hmac.New(sha512.New, []byte(a.cfg.WebhookSecret))
	_, _ = mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return fmt.Errorf("monnify webhook: invalid signature")
	}
	return nil
}

func normaliseMonnifyStatus(s string) enums.ProviderTransferStatus {
	switch s {
	case "SUCCESS", "COMPLETED":
		return enums.ProviderTransferSuccess
	case "FAILED":
		return enums.ProviderTransferFailed
	case "REVERSED":
		return enums.ProviderTransferReversed
	case "PENDING", "IN_PROGRESS", "AWAITING_PROCESSING",
		"PENDING_AUTHORIZATION", "PENDING_BATCH_AUTHORIZATION":
		return enums.ProviderTransferPending
	default:
		return enums.ProviderTransferPending
	}
}

func (a *Adapter) ParseCollectionWebhook(
    payload []byte,
    signature string,
) (*contracts.CollectionWebhookResult, error) {
    if err := a.verifyWebhookSignature(payload, signature); err != nil {
        return nil, err
    }

    var wh response.CollectionWebhookPayload
    if err := infhttp.UnmarshalJSON(payload, &wh); err != nil {
        return nil, fmt.Errorf("monnify collection webhook: unmarshal: %w", err)
    }

    if wh.EventData.PaymentStatus != "PAID" {
        return nil, fmt.Errorf("monnify collection webhook: non-PAID status %q", wh.EventData.PaymentStatus)
    }

    currency, err := vo.NewCurrencyCode(wh.EventData.Currency)
    if err != nil {
        return nil, fmt.Errorf("monnify collection webhook: invalid currency: %w", err)
    }

    return &contracts.CollectionWebhookResult{
        EventType:        wh.EventType,
        TransactionRef:   wh.EventData.TransactionReference,
        AccountReference: wh.EventData.Product.Reference, // matches your virtual account reference
        AmountMinor:      int64(wh.EventData.AmountPaid * 100),
        SettledMinor:     int64(wh.EventData.SettlementAmount * 100),
        Currency:         currency,
        AccountNumber:    wh.EventData.AccountDetails.AccountNumber,
        BankCode:         wh.EventData.AccountDetails.BankCode,
    }, nil
}

func (a *Adapter) GetWalletBalance(ctx context.Context, accountNumber string) (int64, error) {
    headers, err := a.authHeader(ctx)
    if err != nil {
        return 0, fmt.Errorf("monnify GetWalletBalance: auth: %w", err)
    }

    var resp response.WalletBalanceResponse
    if err := a.httpClient.Get(ctx, infhttp.GetRequest{
        BaseURL:  a.cfg.BaseURL,
        Endpoint: a.cfg.WalletBalanceEndpoint,
        Query:    map[string]string{"accountNumber": accountNumber},
        Headers:  headers,
    }, &resp); err != nil {
        return 0, fmt.Errorf("monnify GetWalletBalance: http: %w", err)
    }

    if !resp.RequestSuccessful {
        return 0, fmt.Errorf("monnify GetWalletBalance: [%s]: %s",
            resp.ResponseCode, resp.ResponseMessage)
    }

    return int64(resp.ResponseBody.AvailableBalance * 100), nil
}