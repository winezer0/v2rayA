package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/pkg/server/jwt"
)

func GetSession(ctx *gin.Context) {
	common.ResponseSuccess(ctx, gin.H{"authenticated": jwt.IsAuthenticated(ctx)})
}

func PostWebSocketTicket(ctx *gin.Context) {
	ticket, err := jwt.IssueWebSocketTicket()
	if err != nil {
		common.ResponseError(ctx, logError(err))
		return
	}
	common.ResponseSuccess(ctx, gin.H{"ticket": ticket})
}
