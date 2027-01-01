package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/domain"
)

type PushHandler struct {
	notif *NotificationHandler
}

func NewPushHandler(n *NotificationHandler) *PushHandler {
	return &PushHandler{notif: n}
}

func (h *PushHandler) Send(c *gin.Context) { h.notif.sendByChannel(c, domain.ChannelPush) }