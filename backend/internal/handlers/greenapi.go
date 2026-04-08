package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sailybaev/greenapi/internal/models"
	"github.com/sailybaev/greenapi/internal/services"
)

type GreenAPIHandler struct {
	svc *services.GreenAPIService
}

func NewGreenAPIHandler(svc *services.GreenAPIService) *GreenAPIHandler {
	return &GreenAPIHandler{svc: svc}
}

func (h *GreenAPIHandler) GetSettings(c *gin.Context) {
	var req models.InstanceCredentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Error: err.Error()})
		return
	}

	data, err := h.svc.GetSettings(req.IDInstance, req.APITokenInstance)
	if err != nil {
		c.JSON(http.StatusBadGateway, models.APIResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Data: data})
}

func (h *GreenAPIHandler) GetStateInstance(c *gin.Context) {
	var req models.InstanceCredentials
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Error: err.Error()})
		return
	}

	data, err := h.svc.GetStateInstance(req.IDInstance, req.APITokenInstance)
	if err != nil {
		c.JSON(http.StatusBadGateway, models.APIResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Data: data})
}

func (h *GreenAPIHandler) SendMessage(c *gin.Context) {
	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Error: err.Error()})
		return
	}

	data, err := h.svc.SendMessage(&req)
	if err != nil {
		c.JSON(http.StatusBadGateway, models.APIResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Data: data})
}

func (h *GreenAPIHandler) SendFileByURL(c *gin.Context) {
	var req models.SendFileByURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Error: err.Error()})
		return
	}

	data, err := h.svc.SendFileByURL(&req)
	if err != nil {
		c.JSON(http.StatusBadGateway, models.APIResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Data: data})
}
