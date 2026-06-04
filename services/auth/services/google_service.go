package services

import "context"

type GoogleService interface {
	AuthURL(ctx context.Context) (url string, err error)
	Exchange(ctx context.Context, state, code string) (token string, err error)
}
