package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/fahmialfareza/sewa-motor-app/apps/backend/internal/domain"
	"github.com/google/uuid"
)

func TestAuthenticateEnforcesAbsoluteSessionLifetime(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	maxAge := 90 * 24 * time.Hour
	principalCreated := func(age time.Duration) domain.Principal {
		return domain.Principal{
			SessionID: uuid.New(), UserID: uuid.New(), ContextKind: domain.ContextTenant,
			TenantID: domain.InitialTenantID(), MembershipID: uuid.New(), DataSpaceID: uuid.New(),
			DataMode: domain.DataModeProduction, SessionCreatedAt: now.Add(-age),
		}
	}
	newService := func(repo *authRecoveryRepository, index *memorySessionIndex, maxAge time.Duration) Auth {
		return Auth{
			Repo: repo, Tokens: fixedAuthTokens{hash: []byte("token-hash")}, Sessions: index,
			SessionMaxAge: maxAge, Now: func() time.Time { return now },
		}
	}

	t.Run("fresh session authenticates", func(t *testing.T) {
		repo := &authRecoveryRepository{retiredPrincipal: principalCreated(maxAge - time.Minute)}
		auth := newService(repo, &memorySessionIndex{entries: map[string]uuid.UUID{}}, maxAge)
		if _, err := auth.Authenticate(context.Background(), "token"); err != nil {
			t.Fatalf("fresh session rejected: %v", err)
		}
	})

	t.Run("expired session is unauthorized", func(t *testing.T) {
		repo := &authRecoveryRepository{retiredPrincipal: principalCreated(maxAge + time.Minute)}
		auth := newService(repo, &memorySessionIndex{entries: map[string]uuid.UUID{}}, maxAge)
		authentication, err := auth.Authenticate(context.Background(), "token")
		if !domain.IsCode(err, domain.CodeUnauthorized) || authentication.Principal.SessionID != uuid.Nil {
			t.Fatalf("expired session result = %+v, %v", authentication, err)
		}
	})

	t.Run("expired session cannot use tenant-access recovery", func(t *testing.T) {
		repo := &authRecoveryRepository{
			retiredPrincipal: principalCreated(maxAge + time.Minute),
			retiredError:     domain.NewError(domain.CodeMembershipInactive, "terminal revoked"),
		}
		auth := newService(repo, &memorySessionIndex{entries: map[string]uuid.UUID{}}, maxAge)
		authentication, err := auth.Authenticate(context.Background(), "token")
		if !domain.IsCode(err, domain.CodeUnauthorized) || authentication.RecoverableTenantAccess {
			t.Fatalf("expired recoverable session result = %+v, %v", authentication, err)
		}
	})

	t.Run("expired cached session is evicted", func(t *testing.T) {
		expired := principalCreated(maxAge + time.Minute)
		repo := &authRecoveryRepository{sessionPrincipal: expired}
		index := &memorySessionIndex{entries: map[string]uuid.UUID{"token-hash": expired.SessionID}}
		auth := newService(repo, index, maxAge)
		if _, err := auth.Authenticate(context.Background(), "token"); !domain.IsCode(err, domain.CodeUnauthorized) {
			t.Fatalf("expired cached session error = %v", err)
		}
		if len(index.entries) != 0 {
			t.Fatalf("expired session left in cache: %+v", index.entries)
		}
	})

	t.Run("zero max age disables expiry", func(t *testing.T) {
		repo := &authRecoveryRepository{retiredPrincipal: principalCreated(10 * 365 * 24 * time.Hour)}
		auth := newService(repo, &memorySessionIndex{entries: map[string]uuid.UUID{}}, 0)
		if _, err := auth.Authenticate(context.Background(), "token"); err != nil {
			t.Fatalf("expiry disabled but session rejected: %v", err)
		}
	})
}
