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
	"github.com/v2rayA/v2rayA/server/service"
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

type localInboundShareRequest struct {
	Target  string `json:"target"`
	Address string `json:"address"`
	Remarks string `json:"remarks"`
}

func PostLocalInboundShare(ctx *gin.Context) {
	var req localInboundShareRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		common.ResponseError(ctx, badRequest("local inbound share", fmt.Errorf("request body is not valid JSON: %v", err)))
		return
	}
	link, err := buildLocalInboundShareLink(service.GetPorts(), service.GetSetting().PortSharing, req.Target, req.Address, req.Remarks)
	if err != nil {
		common.ResponseError(ctx, common.Coded("LOCAL_INBOUND_SHARE_INVALID", logError(err), map[string]interface{}{"target": req.Target}))
		return
	}
	common.ResponseSuccess(ctx, gin.H{"link": link})
}

func buildCustomInboundShareLink(inbound configure.CustomInbound, rawAddress, rawRemarks string) (string, error) {
	if inbound.Port < 1 || inbound.Port > 65535 {
		return "", fmt.Errorf("inbound %q has an invalid port", inbound.Tag)
	}
	address, remarks, err := normalizeShareDetails(rawAddress, rawRemarks, inbound.Tag)
	if err != nil {
		return "", err
	}
	if !isLoopbackShareAddress(address) && !inbound.AllowLANConn {
		return "", fmt.Errorf("inbound %q only listens on loopback and cannot be shared to a network address", inbound.Tag)
	}
	var link string
	switch inbound.Protocol {
	case "socks":
		if strings.TrimSpace(inbound.Username) == "" || strings.TrimSpace(inbound.Password) == "" {
			return "", fmt.Errorf("inbound %q needs both a username and a password to share", inbound.Tag)
		}
		link = (&serverObj.SOCKS{
			Name: remarks, Server: address, Port: inbound.Port,
			Username: inbound.Username, Password: inbound.Password, Protocol: "socks5",
		}).ExportToURL()
	case "http":
		if strings.TrimSpace(inbound.Username) == "" || strings.TrimSpace(inbound.Password) == "" {
			return "", fmt.Errorf("inbound %q needs both a username and a password to share", inbound.Tag)
		}
		link = (&serverObj.HTTP{
			Name: remarks, Server: address, Port: inbound.Port,
			Username: inbound.Username, Password: inbound.Password, Protocol: "http-proxy",
		}).ExportToURL()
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

func buildLocalInboundShareLink(ports configure.Ports, portSharing bool, target, rawAddress, rawRemarks string) (string, error) {
	protocol := ""
	port := 0
	switch target {
	case "socks5":
		protocol, port = "socks", ports.Socks5
	case "http":
		protocol, port = "http", ports.Http
	case "socks5WithPac":
		protocol, port = "socks", ports.Socks5WithPac
	case "httpWithPac":
		protocol, port = "http", ports.HttpWithPac
	default:
		return "", fmt.Errorf("unsupported local inbound target %q", target)
	}
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("local inbound %q is disabled or has an invalid port", target)
	}
	address, remarks, err := normalizeShareDetails(rawAddress, rawRemarks, target)
	if err != nil {
		return "", err
	}
	loopbackAddress := isLoopbackShareAddress(address)
	if !loopbackAddress && !portSharing {
		return "", fmt.Errorf("built-in proxy inbounds only listen on loopback while LAN connections are disabled")
	}
	username, password := "", ""
	if ports.LocalAuthentication.Enabled {
		username = ports.LocalAuthentication.Username
		password = ports.LocalAuthentication.Password
		if err := configure.ValidateLocalAuthentication(username, password); err != nil {
			return "", fmt.Errorf("local inbound authentication is enabled but invalid: %w", err)
		}
	}
	if !loopbackAddress && !configure.HasValidLocalAuthentication(ports.LocalAuthentication) {
		return "", fmt.Errorf("built-in proxy inbounds require valid authentication before sharing to a network address")
	}
	var link string
	switch protocol {
	case "socks":
		link = (&serverObj.SOCKS{
			Name: remarks, Server: address, Port: port,
			Username: username, Password: password, Protocol: "socks5",
		}).ExportToURL()
	case "http":
		link = (&serverObj.HTTP{
			Name: remarks, Server: address, Port: port,
			Username: username, Password: password, Protocol: "http-proxy",
		}).ExportToURL()
	}
	if link == "" {
		return "", fmt.Errorf("failed to create a share link for local inbound %q", target)
	}
	return link, nil
}

func isLoopbackShareAddress(address string) bool {
	if strings.EqualFold(strings.TrimSuffix(address, "."), "localhost") {
		return true
	}
	ip := net.ParseIP(address)
	return ip != nil && ip.IsLoopback()
}

func normalizeShareDetails(rawAddress, rawRemarks, fallbackRemarks string) (string, string, error) {
	if utf8.RuneCountInString(strings.TrimSpace(rawRemarks)) > 200 {
		return "", "", fmt.Errorf("remarks may contain at most 200 characters")
	}
	address, err := normalizeCustomInboundShareAddress(rawAddress)
	if err != nil {
		return "", "", err
	}
	remarks := strings.TrimSpace(rawRemarks)
	if remarks == "" {
		remarks = fallbackRemarks
	}
	return address, remarks, nil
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
