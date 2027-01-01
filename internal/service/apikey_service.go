package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/yourorg/notification-service/internal/config"
	"github.com/yourorg/notification-service/internal/domain"
	"github.com/yourorg/notification-service/internal/pkg/crypto"
	"github.com/yourorg/notification-service/internal/repository/postgres"
)

type APIKeyService struct {
	repo *postgres.APIKeyRepo
	cfg  *config.Config
}

func NewAPIKeyService(repo *postgres.APIKeyRepo, cfg *config.Config) *APIKeyService {
	return &APIKeyService{repo: repo, cfg: cfg}
}

type CreateKeyResult struct {
	Key   *domain.APIKey
	Raw   string
	Prefix string
}

func (s *APIKeyService) Create(ctx context.Context, orgID uuid.UUID, name, scopes string) (*CreateKeyResult, error) {
	raw, prefix, hash := crypto.GenerateAPIKey(s.cfg.Auth.APIKeyPepper)
	k := &domain.APIKey{
		ID: uuid.New(), OrganizationID: orgID, Name: name,
		KeyPrefix: prefix, KeyHash: hash, Scopes: scopes, IsActive: true,
	}
	if err := s.repo.Create(ctx, k); err != nil {
		return nil, err
	}
	return &CreateKeyResult{Key: k, Raw: raw, Prefix: prefix}, nil
}

func (s *APIKeyService) List(ctx context.Context, orgID uuid.UUID) ([]domain.APIKey, error) {
	return s.repo.ListByOrg(ctx, orgID)
}

func (s *APIKeyService) Revoke(ctx context.Context, orgID, id uuid.UUID) error {
	return s.repo.Revoke(ctx, orgID, id)
}