package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Provider struct {
	*AggregateRoot

	code         string
	name         string
	providerType enums.ProviderType
	baseURL      string
	isActive     bool
	config       map[string]any

	settlementAccounts []entities.SettlementAccount
	webhooks           []entities.ProviderWebhook

	seenEventIDs map[string]bool

	createdAt time.Time
	updatedAt time.Time
}

func NewProviderAggregate(
	id, code, name string,
	providerType enums.ProviderType,
	baseURL string,
) *Provider {
	now := time.Now().UTC()

	p := &Provider{
		AggregateRoot: NewAggregateRoot(id, 0),
		code:          code,
		name:          name,
		providerType:  providerType,
		baseURL:       baseURL,
		isActive:      true,
		seenEventIDs:  make(map[string]bool),
		createdAt:     now,
		updatedAt:     now,
	}

	p.RaiseEvent(types.NewProviderRegisteredEvent(
		id,
		code,
		name,
		string(providerType),
	))

	return p
}

func ReconstituteProviderAggregate(
	id string,
	version int,
	code, name string,
	providerType enums.ProviderType,
	baseURL string,
	isActive bool,
	createdAt, updatedAt time.Time,
) *Provider {
	return &Provider{
		AggregateRoot: NewAggregateRoot(id, version),
		code:          code,
		name:          name,
		providerType:  providerType,
		baseURL:       baseURL,
		isActive:      isActive,
		seenEventIDs:  make(map[string]bool),
		createdAt:     createdAt,
		updatedAt:     updatedAt,
	}
}

func (p *Provider) Code() string                                     { return p.code }
func (p *Provider) Name() string                                     { return p.name }
func (p *Provider) ProviderType() enums.ProviderType                 { return p.providerType }
func (p *Provider) BaseURL() string                                  { return p.baseURL }
func (p *Provider) IsActive() bool                                   { return p.isActive }
func (p *Provider) SettlementAccounts() []entities.SettlementAccount { return p.settlementAccounts }
func (p *Provider) Webhooks() []entities.ProviderWebhook             { return p.webhooks }
func (p *Provider) Config() map[string]any {
	return p.config
}
func (p *Provider) SetConfig(cfg map[string]any) {
	p.config = cfg
	p.updatedAt = time.Now().UTC()
}

func (p *Provider) AddSettlementAccount(sa entities.SettlementAccount) error {
	if !p.isActive {
		return fmt.Errorf("provider %s is inactive", p.code)
	}
	p.settlementAccounts = append(p.settlementAccounts, sa)
	p.updatedAt = time.Now().UTC()
	return nil
}

func (p *Provider) FindSettlementAccount(currency vo.CurrencyCode) (*entities.SettlementAccount, error) {
	for i := range p.settlementAccounts {
		if p.settlementAccounts[i].Currency() == currency && p.settlementAccounts[i].IsActive() {
			return &p.settlementAccounts[i], nil
		}
	}
	return nil, fmt.Errorf("no active %s settlement account for provider %s", currency, p.code)
}

func (p *Provider) ReceiveWebhook(wh entities.ProviderWebhook) error {
	if !p.isActive {
		return fmt.Errorf("provider %s is inactive — webhook rejected", p.code)
	}
	if wh.EventID() != "" && p.seenEventIDs[wh.EventID()] {
		return ErrDuplicateWebhook
	}
	if wh.EventID() != "" {
		p.seenEventIDs[wh.EventID()] = true
	}

	p.webhooks = append(p.webhooks, wh)
	p.updatedAt = time.Now().UTC()

	p.RaiseEvent(types.NewWebhookReceivedEvent(
		p.ID(),
		wh.EventType(),
		wh.EventID(),
	))

	return nil
}

func (p *Provider) Deactivate() error {
	if !p.isActive {
		return errors.New("provider is already inactive")
	}
	p.isActive = false
	p.updatedAt = time.Now().UTC()
	return nil
}

func (p *Provider) Activate() {
	p.isActive = true
	p.updatedAt = time.Now().UTC()
}

func (p *Provider) LoadChildren(accounts []entities.SettlementAccount, webhooks []entities.ProviderWebhook) {
	p.settlementAccounts = accounts
	p.webhooks = webhooks

	for _, wh := range webhooks {
		if wh.EventID() != "" {
			p.seenEventIDs[wh.EventID()] = true
		}
	}
}

var ErrDuplicateWebhook = errors.New("webhook with this event_id has already been received")
