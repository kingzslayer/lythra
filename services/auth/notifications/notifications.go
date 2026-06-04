package notifications

import (
	"embed"

	"lythra.ai/pkg/email"
	"lythra.ai/services/auth/models/dto"
)

//go:embed templates/*.html
var templatesFS embed.FS

const (
	inviteTemplate = "invite.html"
	otpTemplate    = "otp.html"
)

type Renderer struct {
	renderer *email.Renderer
}

func NewRenderer() (*Renderer, error) {
	renderer, err := email.New(templatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Renderer{renderer: renderer}, nil
}

func (r *Renderer) Invite(data dto.InviteEmailData) (string, error) {
	return r.renderer.Render(inviteTemplate, data)
}

func (r *Renderer) OTP(data dto.OtpEmailData) (string, error) {
	return r.renderer.Render(otpTemplate, data)
}
