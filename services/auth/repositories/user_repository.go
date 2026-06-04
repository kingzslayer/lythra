package repositories

import (
	"context"

	"lythra.ai/services/auth/models/db/postgres"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*postgres.User, error)
	GetByID(ctx context.Context, id string) (*postgres.User, error)
	ListByIDs(ctx context.Context, ids []string) ([]postgres.User, error)
	Create(ctx context.Context, user *postgres.User) error
	Update(ctx context.Context, user *postgres.User) error
}
