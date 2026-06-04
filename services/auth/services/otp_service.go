package services

import "context"

type OtpService interface {
	Request(ctx context.Context, email, ip string) error
	Verify(ctx context.Context, email, code, name string) (token string, err error)
}
