package constants

const (
	SessionKeyPrefix              = "auth:session:"
	OtpKeyPrefix                  = "auth:otp:"
	OtpRateKeyPrefix              = "auth:otp:rate:"
	OtpIPRateKeyPrefix            = "auth:otp:rate:ip:"
	OtpAttemptPrefix              = "auth:otp:attempt:"
	OAuthStateKeyPrefix           = "auth:oauth:state:"
	UserStatusCacheKeyPrefix      = "auth:user:status:"
	WorkspaceMemberCacheKeyPrefix = "auth:workspace:member:"
	WorkspaceStatusCacheKeyPrefix = "auth:workspace:status:"
	InviteRateKeyPrefix           = "auth:invite:rate:"

	OAuthStateTTLSeconds                   = 300
	UserStatusCacheTTLSeconds              = 60
	WorkspaceMemberCacheTTLSeconds         = 60
	WorkspaceMemberNegativeCacheTTLSeconds = 10
	WorkspaceStatusCacheTTLSeconds         = 60
)
