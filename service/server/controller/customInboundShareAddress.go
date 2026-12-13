package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/server/service"
)

func GetCustomInboundShareAddresses(ctx *gin.Context) {
	addresses, err := service.GetCustomInboundShareAddresses()
	if err != nil {
		common.ResponseError(ctx, logError(err))
		return
	}
	common.ResponseSuccess(ctx, gin.H{"addresses": addresses})
}

func GetCustomInboundPublicIP(ctx *gin.Context) {
	ip, err := service.GetCustomInboundPublicIP(ctx.Request.Context())
	if err != nil {
		common.ResponseError(ctx, logError(err))
		return
	}
	common.ResponseSuccess(ctx, gin.H{"ip": ip})
}
