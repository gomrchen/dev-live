package middleware

import (
	"net"
	"os"
	"strings"

	"go_source/api/common"

	"github.com/gogf/gf/v2/net/ghttp"
)

// IPBlacklist 基于环境变量 IP_BLACKLIST 的访问拦截。
// 支持精确 IP 与 CIDR 网段，逗号/空格分隔，例如：
//
//	IP_BLACKLIST="203.0.113.7,10.0.0.0/8,2001:db8::/32"
//
// 命中黑名单的请求直接返回 403，不进入后续业务。
func IPBlacklist(r *ghttp.Request) {
	exact, nets := parseIPBlacklist(os.Getenv("IP_BLACKLIST"))
	if len(exact) == 0 && len(nets) == 0 {
		r.Middleware.Next()
		return
	}
	if ipBlocked(r.GetClientIp(), exact, nets) {
		common.Error(r, common.CodeForbidden, "访问被拒绝")
		r.ExitAll()
		return
	}
	r.Middleware.Next()
}

// parseIPBlacklist 纯解析：返回精确 IP 集合与 CIDR 网段列表。
// 非法项被忽略，不影响其余规则生效。
func parseIPBlacklist(s string) (map[string]bool, []*net.IPNet) {
	exact := make(map[string]bool)
	var nets []*net.IPNet
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n'
	})
	for _, item := range fields {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if strings.Contains(item, "/") {
			if _, ipnet, err := net.ParseCIDR(item); err == nil {
				nets = append(nets, ipnet)
			}
			continue
		}
		if ip := net.ParseIP(item); ip != nil {
			exact[ip.String()] = true
		}
	}
	return exact, nets
}

// ipBlocked 判断客户端 IP 是否命中黑名单（精确或网段）。
func ipBlocked(clientIP string, exact map[string]bool, nets []*net.IPNet) bool {
	ip := net.ParseIP(strings.TrimSpace(clientIP))
	if ip == nil {
		return false
	}
	if exact[ip.String()] {
		return true
	}
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
