package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/domain"
)

// EmailHandler is a thin wrapper; core logic lives in NotificationHandler.sendByChannel.
type EmailHandler struct {
	notif *NotificationHandler
}

func NewEmailHandler(n *NotificationHandler) *EmailHandler {
	return &EmailHandler{notif: n}
}

func (h *EmailHandler) Send(c *gin.Context) { h.notif.sendByChannel(c, domain.ChannelEmail) }