package domain

import "errors"

var (
	ErrNegativeMoney      = errors.New("money amount cannot be negative")
	ErrCurrencyMismatch   = errors.New("currency mismatch")
	ErrInsufficientFunds  = errors.New("insufficient funds")
	ErrInvalidCurrency    = errors.New("currency code must be 3 uppercase letters")
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrInvalidPhone       = errors.New("invalid phone number")
	ErrInvalidNUBAN       = errors.New("NUBAN must be exactly 10 digits")
	ErrInvalidCustomerNo  = errors.New("customer number must be NBKxxxxxxxxxx (13 chars)")
	ErrInvalidWalletNo    = errors.New("wallet number must be WLTxxxxxxxxxx (13 chars)")
	ErrInvalidMaskedPAN   = errors.New("masked PAN must match xxxxxx******xxxx")
	ErrInvalidCardExpiry  = errors.New("expiry month must be 1–12")
	ErrInvalidCountry     = errors.New("country code must be 2 uppercase letters")
	ErrInvalidPercentage  = errors.New("percentage share must be > 0 and ≤ 100")
	ErrFXSameCurrency     = errors.New("FX base and quote currencies must differ")
	ErrFXNonPositiveRate  = errors.New("FX rates must be positive")
	ErrNegativeRate       = errors.New("interest rate cannot be negative")
	
)