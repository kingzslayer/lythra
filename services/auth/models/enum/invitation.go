package enum

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationRejected InvitationStatus = "rejected"
	InvitationRevoked  InvitationStatus = "revoked"
	InvitationExpired  InvitationStatus = "expired"
)

type InvitationAction string

const (
	InvitationActionAccept InvitationAction = "accept"
	InvitationActionReject InvitationAction = "reject"
)
