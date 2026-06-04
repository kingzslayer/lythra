package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/scope"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/services"
)

type MemberController struct {
	members services.WorkspaceMemberService
}

func NewMemberController(members services.WorkspaceMemberService) *MemberController {
	return &MemberController{members: members}
}

func (m *MemberController) List(c *gin.Context) {
	workspaceID := scope.MustWorkspace(c.Request.Context())
	items, err := m.members.List(c.Request.Context(), workspaceID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.ListMembersResponse{Members: items})
}

func (m *MemberController) ChangeRole(c *gin.Context) {
	var in dto.ChangeRoleRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	targetUserID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	actorID := scope.MustUser(c.Request.Context())
	workspaceID := scope.MustWorkspace(c.Request.Context())
	newRole, err := m.members.ChangeRole(c.Request.Context(), actorID, workspaceID, targetUserID, in.Role)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.ChangeRoleResponse{
		UserID: targetUserID.String(),
		Role:   newRole,
	})
}

func (m *MemberController) Remove(c *gin.Context) {
	targetUserID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	actorID := scope.MustUser(c.Request.Context())
	workspaceID := scope.MustWorkspace(c.Request.Context())
	if err := m.members.Remove(c.Request.Context(), actorID, workspaceID, targetUserID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}
