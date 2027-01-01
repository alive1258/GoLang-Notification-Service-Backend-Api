package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/yourorg/notification-service/internal/domain"
)

type SMSHandler struct {
	notif *NotificationHandler
}

func NewSMSHandler(n *NotificationHandler) *SMSHandler {
	return &SMSHandler{notif: n}
}

func (h *SMSHandler) Send(c *gin.Context) { h.notif.sendByChannel(c, domain.ChannelSMS) }