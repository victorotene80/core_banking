package exchangerate

import (
	"context"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/shared/config"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/fx/exchangerate/response"
	infhttp "github.com/victorotene80/core_banking/internal/infrastructure/http"
)

type Provider struct {
	httpClient *infhttp.Client
	cfg        config.ExchangeRateConfig
}

func New(httpClient *infhttp.Client, cfg config.ExchangeRateConfig) *Provider {
	return &Provider{httpClient: httpClient, cfg: cfg}
}

func (p *Provider) GetRate(
	ctx context.Context,
	base, quote vo.CurrencyCode,
) (vo.FXRate, error) {
	var endpoint string
	if p.cfg.APIKey != "" {
		endpoint = fmt.Sprintf("/v6/%s/latest/%s", p.cfg.APIKey, string(base))
	} else {
		endpoint = fmt.Sprintf("/v6/latest/%s", string(base))
	}

	var resp response.RatesResponse
	if err := p.httpClient.Get(ctx, infhttp.GetRequest{
		BaseURL:  p.cfg.BaseURL,
		Endpoint: endpoint,
	}, &resp); err != nil {
		return vo.FXRate{}, fmt.Errorf("exchangerate GetRate %s/%s: http: %w", base, quote, err)
	}

	if resp.Result != "success" {
		return vo.FXRate{}, fmt.Errorf("exchangerate GetRate %s/%s: api error %q",
			base, quote, resp.ErrorType)
	}

	rate, ok := resp.Rates[string(quote)]
	if !ok {
		return vo.FXRate{}, fmt.Errorf("exchangerate GetRate: no rate found for %s/%s",
			base, quote)
	}

	effectiveAt := time.Unix(resp.TimeLastUpdateUnix, 0).UTC()

	return vo.NewFXRate(base, quote, rate, rate, rate, "exchangerateapi", effectiveAt)
}
