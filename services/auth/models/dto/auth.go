package dto

type SendOtpRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type VerifyOtpRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
	Name  string `json:"name,omitempty"`
}

type VerifyOtpResponse struct {
	Token string `json:"token"`
}

type UpdateProfileRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateProfileResponse struct {
	Name string `json:"name"`
}

type MeResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
