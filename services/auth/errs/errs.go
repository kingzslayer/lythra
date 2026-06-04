package errs

import (
	"net/http"

	"lythra.ai/pkg/http/httperr"
)

var (
	UserNotFound = httperr.New("User not found", http.StatusNotFound)

	InvalidCode = httperr.New("Invalid code", http.StatusUnauthorized)
	ExpiredCode = httperr.New("Code has expired, request a new one", http.StatusUnauthorized)

	OtpRateLimited  = httperr.New("Too many code requests, try again later", http.StatusTooManyRequests)
	TooManyAttempts = httperr.New("Too many attempts, request a new code", http.StatusTooManyRequests)

	NameRequired         = httperr.New("Name is required", http.StatusBadRequest)
	GoogleSignInFailed   = httperr.New("Google sign-in failed", http.StatusBadGateway)
	GoogleIdTokenInvalid = httperr.New("Google sign-in failed", http.StatusBadGateway)
	EmailSendFailed      = httperr.New("Could not send verification code", http.StatusBadGateway)

	UserSuspended = httperr.New("Account is suspended", http.StatusUnauthorized)
	UserDisabled  = httperr.New("Account is disabled", http.StatusUnauthorized)

	WorkspaceNotFound     = httperr.New("Workspace not found", http.StatusNotFound)
	WorkspaceNameRequired = httperr.New("Workspace name is required", http.StatusBadRequest)
	ConfirmNameMismatch   = httperr.New("Confirm name does not match workspace name", http.StatusBadRequest)
	WorkspaceArchived     = httperr.New("Workspace is archived and read-only", http.StatusForbidden)
	WorkspaceSuspended    = httperr.New("Workspace is suspended", http.StatusForbidden)

	NotAMember                = httperr.New("You are not a member of this workspace", http.StatusForbidden)
	MemberNotFound            = httperr.New("Member not found", http.StatusNotFound)
	InsufficientRole          = httperr.New("Insufficient permissions", http.StatusForbidden)
	CannotChangeOwnRole       = httperr.New("You cannot change your own role", http.StatusForbidden)
	LastOwnerProtected        = httperr.New("Workspace must have at least one owner", http.StatusConflict)
	AdminCannotAffectOwner    = httperr.New("Admins cannot modify owners", http.StatusForbidden)
	AdminCannotPromoteToOwner = httperr.New("Only owners can promote members to owner", http.StatusForbidden)

	InviteNotFound      = httperr.New("Invitation not found", http.StatusNotFound)
	InviteNotPending    = httperr.New("Invitation is no longer pending", http.StatusConflict)
	InviteExpired       = httperr.New("Invitation has expired", http.StatusGone)
	InviteNotForYou     = httperr.New("Invitation is not addressed to your email", http.StatusForbidden)
	InviteRateLimited     = httperr.New("Workspace invite limit reached for today", http.StatusTooManyRequests)
	InvalidInviteAction   = httperr.New("Invite action must be accept or reject", http.StatusBadRequest)
	InviteEmailSendFailed = httperr.New("Could not send invitation email", http.StatusBadGateway)
)
