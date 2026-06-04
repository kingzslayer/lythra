package dto

type InviteEmailData struct {
	WorkspaceName string
	InviterName   string
	InviterEmail  string
	Role          string
	AcceptURL     string
	TTLDays       int
}

type OtpEmailData struct {
	Code          string
	ExpiryMinutes int
}
