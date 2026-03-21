package handler

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application/command"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// SyncProviderBalanceHandler reconciles our shadow balance against the live
// balance reported by the provider (Monnify).
//
// Both journal entries are GL-only — no wallet balance changes.
// Post() receives an empty wallets map.
// Post() is called INSIDE the transaction.
type SyncProviderBalanceHandler struct {
	bankingProvider appcontracts.BankingProvider
	providerRepo    repository.ProviderRepository
	journalRepo     repository.JournalRepository
	uow             appcontracts.UnitOfWork
}

func NewSyncProviderBalanceHandler(
	bp appcontracts.BankingProvider,
	providerRepo repository.ProviderRepository,
	journalRepo repository.JournalRepository,
	uow appcontracts.UnitOfWork,
) *SyncProviderBalanceHandler {
	return &SyncProviderBalanceHandler{
		bankingProvider: bp,
		providerRepo:    providerRepo,
		journalRepo:     journalRepo,
		uow:             uow,
	}
}

func (h *SyncProviderBalanceHandler) Handle(
	ctx context.Context,
	cmd command.SyncProviderBalanceCommand,
) error {
	// 1. Load provider
	provider, err := h.providerRepo.GetActiveByCode(ctx, cmd.ProviderCode)
	if err != nil {
		return fmt.Errorf("sync provider balance: load provider %q: %w", cmd.ProviderCode, err)
	}

	// 2. Load settlement account — account number lives on the entity,
	//    not passed via command. Extend with Currency field if multi-currency sync needed.
	sa, err := h.providerRepo.GetSettlementAccountByCurrency(
		ctx, provider.ID(), vo.CurrencyCode("NGN"),
	)
	if err != nil {
		return fmt.Errorf("sync provider balance: load settlement account: %w", err)
	}

	// 3. Fetch live balance from provider using account number on the entity
	liveMinor, err := h.bankingProvider.GetWalletBalance(ctx, sa.AccountNumber())
	if err != nil {
		return fmt.Errorf("sync provider balance: fetch live balance: %w", err)
	}

	liveBalance, err := vo.NewMoneyFromMinor(liveMinor, sa.Currency())
	if err != nil {
		return fmt.Errorf("sync provider balance: construct live balance: %w", err)
	}

	// 4. Idempotency — nothing to do if already in sync
	if sa.ShadowBalance().MinorUnits() == liveMinor {
		return nil
	}

	// 5. Compute delta
	deltaMinor := liveMinor - sa.ShadowBalance().MinorUnits()
	isDeficit := deltaMinor < 0
	if isDeficit {
		deltaMinor = -deltaMinor
	}

	deltaAmount, err := vo.NewMoneyFromMinor(deltaMinor, sa.Currency())
	if err != nil {
		return fmt.Errorf("sync provider balance: construct delta: %w", err)
	}

	// 6. Build adjusting journal
	journalID := uuid.NewString()
	description := fmt.Sprintf(
		"Balance sync %s NGN — live=%d shadow=%d",
		cmd.ProviderCode, liveMinor, sa.ShadowBalance().MinorUnits(),
	)
	if isDeficit {
		description = "[DEFICIT] " + description
	}

	journal := aggregates.NewJournalAggregate(
		journalID,
		vo.NewJournalRef(),
		description,
		"provider_sync",
		nil,
		sa.Currency(),
		time.Now().UTC(),
		nil,
	)

	if !isDeficit {
		// Provider has more than our shadow shows (surplus).
		//   DR 1110  NGN Settlement  (asset up — confirmed at provider)
		//   CR 2910  Payment Suspense (pending reconciliation)
		dr := entities.NewGLEntry(uuid.NewString(), journalID, 1,
			enums.Debit, vo.GLNGNSettlement, deltaAmount)
		dr.SetNarration(cmd.ProviderCode + " balance sync: asset increase")

		cr := entities.NewGLEntry(uuid.NewString(), journalID, 2,
			enums.Credit, vo.GLPaymentSuspense, deltaAmount)
		cr.SetNarration(cmd.ProviderCode + " balance sync: suspense pending recon")

		if err := journal.AddEntry(*dr); err != nil {
			return fmt.Errorf("sync balance: add dr entry: %w", err)
		}
		if err := journal.AddEntry(*cr); err != nil {
			return fmt.Errorf("sync balance: add cr entry: %w", err)
		}
	} else {
		// Our shadow shows more than provider has — deficit, alert ops.
		//   DR 2910  Payment Suspense (reduce excess suspense)
		//   CR 1110  NGN Settlement   (asset down)
		dr := entities.NewGLEntry(uuid.NewString(), journalID, 1,
			enums.Debit, vo.GLPaymentSuspense, deltaAmount)
		dr.SetNarration("[DEFICIT] " + cmd.ProviderCode + " balance sync: excess suspense")

		cr := entities.NewGLEntry(uuid.NewString(), journalID, 2,
			enums.Credit, vo.GLNGNSettlement, deltaAmount)
		cr.SetNarration("[DEFICIT] " + cmd.ProviderCode + " balance sync: asset reduction")

		if err := journal.AddEntry(*dr); err != nil {
			return fmt.Errorf("sync balance deficit: add dr entry: %w", err)
		}
		if err := journal.AddEntry(*cr); err != nil {
			return fmt.Errorf("sync balance deficit: add cr entry: %w", err)
		}
	}

	// 7. Update shadow and provider balance on the entity in memory
	sa.UpdateProviderBalance(liveBalance)
	sa.UpdateShadowBalance(liveBalance)

	// 8. Persist atomically — Post() INSIDE the transaction
	return h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Both entries are GL-only — empty wallets map
		if err := journal.Post(nil, map[string]*aggregates.Wallet{}); err != nil {
			return fmt.Errorf("sync balance: post journal: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, journal); err != nil {
			return fmt.Errorf("sync balance: save journal: %w", err)
		}
		if err := h.providerRepo.SaveSettlementAccount(txCtx, sa); err != nil {
			return fmt.Errorf("sync balance: save settlement account: %w", err)
		}
		return nil
	})
}