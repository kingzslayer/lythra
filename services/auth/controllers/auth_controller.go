package controllers

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"lythra.ai/pkg/config"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/scope"
	authconfig "lythra.ai/services/auth/config"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/mappers"
	"lythra.ai/services/auth/services"
)

type AuthController struct {
	otp      services.OtpService
	google   services.GoogleService
	profile  services.ProfileService
	session  services.SessionService
	web      *config.WebConfig
	oauthCfg *authconfig.OAuthConfig
}

func NewAuthController(otp services.OtpService, google services.GoogleService, profile services.ProfileService, session services.SessionService, web *config.WebConfig, oauthCfg *authconfig.OAuthConfig) *AuthController {
	return &AuthController{otp: otp, google: google, profile: profile, session: session, web: web, oauthCfg: oauthCfg}
}

func (a *AuthController) RequestOtp(c *gin.Context) {
	var in dto.SendOtpRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	if err := a.otp.Request(c.Request.Context(), in.Email, c.ClientIP()); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMessage(c, "Verification code sent", struct{}{})
}

func (a *AuthController) VerifyOtp(c *gin.Context) {
	var in dto.VerifyOtpRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	token, err := a.otp.Verify(c.Request.Context(), in.Email, in.Code, in.Name)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.VerifyOtpResponse{Token: token})
}

func (a *AuthController) GoogleRedirect(c *gin.Context) {
	authURL, err := a.google.AuthURL(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.Redirect(http.StatusFound, authURL)
}

func (a *AuthController) GoogleCallback(c *gin.Context) {
	state := c.Query("state")
	code := c.Query("code")
	if state == "" || code == "" {
		httpx.Error(c, errs.GoogleSignInFailed)
		return
	}
	token, err := a.google.Exchange(c.Request.Context(), state, code)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	redirect := fmt.Sprintf("%s%s#token=%s",
		a.web.AppBaseURL(), a.oauthCfg.FrontendCallbackPath(), url.QueryEscape(token))
	c.Redirect(http.StatusFound, redirect)
}

func (a *AuthController) Me(c *gin.Context) {
	uid := scope.MustUser(c.Request.Context())
	user, err := a.profile.Get(c.Request.Context(), uid.String())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mappers.ToMeResponse(user))
}

func (a *AuthController) UpdateProfile(c *gin.Context) {
	var in dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	uid := scope.MustUser(c.Request.Context())
	user, err := a.profile.Update(c.Request.Context(), uid.String(), in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mappers.ToUpdateProfileResponse(user))
}

func (a *AuthController) Logout(c *gin.Context) {
	token := httpx.BearerToken(c)
	if token != "" {
		if err := a.session.Logout(c.Request.Context(), token); err != nil {
			httpx.Error(c, err)
			return
		}
	}
	httpx.OKWithMessage(c, "Logged out", struct{}{})
}
