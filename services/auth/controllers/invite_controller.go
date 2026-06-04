package controllers

import (
	"github.com/gin-gonic/gin"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/scope"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/services"
)

type InviteController struct {
	invites services.InviteService
}

func NewInviteController(invites services.InviteService) *InviteController {
	return &InviteController{invites: invites}
}

func (i *InviteController) ListMine(c *gin.Context) {
	userID := scope.MustUser(c.Request.Context())
	items, err := i.invites.ListPendingForUser(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.ListPendingInvitesResponse{Invites: items})
}

func (i *InviteController) Respond(c *gin.Context) {
	var in dto.RespondInviteRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	userID := scope.MustUser(c.Request.Context())
	out, err := i.invites.Respond(c.Request.Context(), userID, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (i *InviteController) Send(c *gin.Context) {
	var in dto.SendInviteRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	actorID := scope.MustUser(c.Request.Context())
	workspaceID := scope.MustWorkspace(c.Request.Context())
	if err := i.invites.Send(c.Request.Context(), actorID, workspaceID, in); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.SendInviteResponse{Status: "sent"})
}
