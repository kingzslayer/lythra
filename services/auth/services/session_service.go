package services

import "context"

type SessionService interface {
	Issue(ctx context.Context, userID string) (token string, err error)
	Logout(ctx context.Context, token string) error
}
