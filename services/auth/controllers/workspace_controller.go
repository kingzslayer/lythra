package controllers

import (
	"github.com/gin-gonic/gin"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/scope"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/mappers"
	"lythra.ai/services/auth/services"
)

type WorkspaceController struct {
	workspaces services.WorkspaceService
}

func NewWorkspaceController(workspaces services.WorkspaceService) *WorkspaceController {
	return &WorkspaceController{workspaces: workspaces}
}

func (w *WorkspaceController) List(c *gin.Context) {
	userID := scope.MustUser(c.Request.Context())
	items, err := w.workspaces.List(c.Request.Context(), userID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, dto.ListWorkspacesResponse{Workspaces: items})
}

func (w *WorkspaceController) Get(c *gin.Context) {
	workspaceID := scope.MustWorkspace(c.Request.Context())
	workspace, err := w.workspaces.Get(c.Request.Context(), workspaceID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mappers.ToWorkspaceResponse(workspace))
}

func (w *WorkspaceController) Create(c *gin.Context) {
	var in dto.CreateWorkspaceRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	userID := scope.MustUser(c.Request.Context())
	workspace, err := w.workspaces.Create(c.Request.Context(), userID, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, "Workspace created", mappers.ToWorkspaceResponse(workspace))
}

func (w *WorkspaceController) Update(c *gin.Context) {
	var in dto.UpdateWorkspaceRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	workspaceID := scope.MustWorkspace(c.Request.Context())
	workspace, err := w.workspaces.Update(c.Request.Context(), workspaceID, in)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, mappers.ToWorkspaceResponse(workspace))
}

func (w *WorkspaceController) Delete(c *gin.Context) {
	var in dto.DeleteWorkspaceRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Error(c, httperr.BadRequest.Wrap(err))
		return
	}
	workspaceID := scope.MustWorkspace(c.Request.Context())
	if err := w.workspaces.Delete(c.Request.Context(), workspaceID, in); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}
