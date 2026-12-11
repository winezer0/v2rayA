package controller

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

type customInboundShareRequest struct {
	Tag     string `json:"tag"`
	Address string `json:"address"`
	Remarks string `json:"remarks"`
}

func PostCustomInboundShare(ctx *gin.Context) {
	var req customInboundShareRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		common.ResponseError(ctx, badRequest("custom inbound share", fmt.Errorf("request body is not valid JSON: %v", err)))
		return
	}
	req.Tag = strings.TrimSpace(req.Tag)
	if req.Tag == "" {
		common.ResponseError(ctx, badRequest("tag", "tag is required"))
		return
	}
	var inbound *configure.CustomInbound
	for _, item := range configure.GetCustomInbounds() {
		if item.Tag == req.Tag {
			copy := item
			inbound = &copy
			break
		}
	}
	if inbound == nil {
		common.ResponseError(ctx, common.Coded("CUSTOM_INBOUND_NOT_FOUND", logError(fmt.Errorf("inbound %q was not found", req.Tag)), map[string]interface{}{"tag": req.Tag}))
		return
	}
	link, err := buildCustomInboundShareLink(*inbound, req.Address, req.Remarks)
	if err != nil {
		common.ResponseError(ctx, common.Coded("CUSTOM_INBOUND_INVALID", logError(err), map[string]interface{}{"tag": req.Tag}))
		return
	}
	common.ResponseSuccess(ctx, gin.H{"link": link})
}

func buildCustomInboundShareLink(inbound configure.CustomInbound, rawAddress, rawRemarks string) (string, error) {
	if inbound.Port < 1 || inbound.Port > 65535 {
		return "", fmt.Errorf("inbound %q has an invalid port", inbound.Tag)
	}
	if utf8.RuneCountInString(strings.TrimSpace(rawRemarks)) > 200 {
		return "", fmt.Errorf("remarks may contain at most 200 characters")
	}
	address, err := normalizeCustomInboundShareAddress(rawAddress)
	if err != nil {
		return "", err
	}
	remarks := strings.TrimSpace(rawRemarks)
	if remarks == "" {
		remarks = inbound.Tag
	}
	var link string
	switch inbound.Protocol {
	case "shadowsocks":
		method := strings.ToLower(strings.TrimSpace(inbound.Method))
		if !configure.IsSupportedSSInboundMethod(method) || !configure.IsValidSSInboundPassword(method, inbound.Password) {
			return "", fmt.Errorf("inbound %q has an invalid Shadowsocks method or password", inbound.Tag)
		}
		link = (&serverObj.Shadowsocks{
			Name:     remarks,
			Server:   address,
			Port:     inbound.Port,
			Password: inbound.Password,
			Cipher:   method,
			Protocol: "shadowsocks",
		}).ExportToURL()
	case "vmess":
		if !configure.IsValidVMessInboundClientID(inbound.ClientID) {
			return "", fmt.Errorf("inbound %q has an invalid VMess client ID", inbound.Tag)
		}
		link = (&serverObj.V2Ray{
			Ps:       remarks,
			Add:      address,
			Port:     strconv.Itoa(inbound.Port),
			ID:       inbound.ClientID,
			Aid:      "0",
			Net:      "tcp",
			V:        "2",
			Protocol: "vmess",
		}).ExportToURL()
	default:
		return "", fmt.Errorf("inbound %q uses unsupported share protocol %q", inbound.Tag, inbound.Protocol)
	}
	if link == "" {
		return "", fmt.Errorf("failed to create a share link for inbound %q", inbound.Tag)
	}
	return link, nil
}

func normalizeCustomInboundShareAddress(value string) (string, error) {
	address := strings.TrimSpace(value)
	if strings.HasPrefix(address, "[") && strings.HasSuffix(address, "]") {
		address = address[1 : len(address)-1]
	}
	if address == "" || strings.ContainsAny(address, " \t\r\n/?#@%\\[]") {
		return "", fmt.Errorf("address must be an IP address or hostname without a scheme or port")
	}
	if ip := net.ParseIP(address); ip != nil {
		return ip.String(), nil
	}
	if strings.Contains(address, ":") {
		return "", fmt.Errorf("address must not include a port; enter the host only")
	}
	hostname := strings.TrimSuffix(address, ".")
	if hostname == "" || len(hostname) > 253 {
		return "", fmt.Errorf("address must be a valid IP address or hostname")
	}
	for _, label := range strings.Split(hostname, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", fmt.Errorf("address must be a valid IP address or hostname")
		}
		for _, character := range label {
			if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') &&
				(character < '0' || character > '9') && character != '-' {
				return "", fmt.Errorf("address must be a valid IP address or hostname")
			}
		}
	}
	return hostname, nil
}
