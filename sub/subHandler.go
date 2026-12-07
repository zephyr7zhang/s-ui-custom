package sub

import (
	"errors"
	"net"
	"strings"

	"github.com/alireza0/s-ui/logger"
	"github.com/alireza0/s-ui/service"

	"github.com/gin-gonic/gin"
)

type SubHandler struct {
	service.SettingService
	SubService
	JsonService
	ClashService
}

func NewSubHandler(g *gin.RouterGroup) {
	a := &SubHandler{}
	a.initRouter(g)
}

func (s *SubHandler) initRouter(g *gin.RouterGroup) {
	g.GET("/:subid", s.subs)
	g.HEAD("/:subid", s.subHeaders)
}

func extractSubRemoteIP(c *gin.Context) string {
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := strings.TrimSpace(c.GetHeader("X-Real-IP")); xri != "" {
		return xri
	}
	if ip := strings.TrimSpace(c.ClientIP()); ip != "" {
		return ip
	}
	if host, _, err := net.SplitHostPort(c.Request.RemoteAddr); err == nil {
		return host
	}
	return c.Request.RemoteAddr
}

func (s *SubHandler) subs(c *gin.Context) {
	var headers []string
	var result *string
	var err error
	subId := c.Param("subid")
	meta := SubRequestMeta{
		InboundTag: strings.TrimSpace(c.Query("inbound")),
		Sid:        strings.TrimSpace(c.Query("sid")),
		Hwid:       strings.TrimSpace(c.GetHeader("x-hwid")),
		UserAgent:  strings.TrimSpace(c.GetHeader("User-Agent")),
		RemoteIP:   extractSubRemoteIP(c),
	}

	format, isFormat := c.GetQuery("format")
	if isFormat {
		switch format {
		case "json":
			result, headers, err = s.JsonService.GetJsonWithMeta(subId, format, meta)
		case "clash":
			result, headers, err = s.ClashService.GetClashWithMeta(subId, meta)
		default:
			result, headers, err = s.SubService.GetSubsWithMeta(subId, meta)
		}
	} else {
		result, headers, err = s.SubService.GetSubsWithMeta(subId, meta)
	}

	if err != nil || result == nil {
		if errors.Is(err, ErrInboundUnavailable) {
			c.String(403, "Inbound unavailable or invalidated")
			return
		}
		logger.Error(err)
		c.String(400, "Error!")
		return
	}

	s.addHeaders(c, headers)

	c.String(200, *result)
}

func (s *SubHandler) subHeaders(c *gin.Context) {
	subId := c.Param("subid")
	client, err := s.SubService.getClientBySubId(subId)
	if err != nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}

	headers := s.SubService.getClientHeaders(client)
	s.addHeaders(c, headers)

	c.Status(200)
}

func (s *SubHandler) addHeaders(c *gin.Context, headers []string) {
	c.Writer.Header().Set("Subscription-Userinfo", headers[0])
	c.Writer.Header().Set("Profile-Update-Interval", headers[1])
	c.Writer.Header().Set("Profile-Title", headers[2])
}
