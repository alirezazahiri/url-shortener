package urlshortenerhandler

import (
	"time"
	"url-shortener/internal/delivery"
	"url-shortener/internal/dto/urlshortenerdto"
	"url-shortener/internal/service/urlshortenersvc"
	"url-shortener/pkg/envelope"
	"url-shortener/pkg/validation"

	"github.com/gin-gonic/gin"
)

type URLShortenerHandler struct {
	server *delivery.Server
	svc    *urlshortenersvc.Service
}

func New(srv *delivery.Server, svc *urlshortenersvc.Service) *URLShortenerHandler {
	return &URLShortenerHandler{
		server: srv,
		svc:    svc,
	}
}

func (ush *URLShortenerHandler) RegisterRoutes() {
	rg := ush.server.RegisterRouteGroup("shortener")
	rg.POST("", ush.shorten)
	rg.GET(":code", ush.retrieve)
}

func (ush *URLShortenerHandler) shorten(c *gin.Context) {
	ctx := c.Request.Context()
	var req urlshortenerdto.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		envelope.Fail(c, 400, "BAD_REQUEST", "bad request")
		return
	}
	err := validation.ValidateURL(req.URL)
	if err != nil {
		envelope.Fail(c, 400, "INVALID_URL", "invalid url")
		return
	}
	var expiry time.Duration
	if req.Expiry > 0 {
		expiry = req.Expiry * time.Second
	}
	res, err := ush.svc.Shorten(ctx, req.URL, expiry)
	if err != nil {
		envelope.Fail(c, 500, "FAILURE", "failed to shorten")
		return
	}
	envelope.OK(c, urlshortenerdto.ShortenResponse{Code: res})
}

func (ush *URLShortenerHandler) retrieve(c *gin.Context) {
	ctx := c.Request.Context()
	code := c.Param("code")
	req := urlshortenerdto.RetrieveRequest{
		Code: code,
	}
	res, err := ush.svc.Retrieve(ctx, req.Code)
	if err != nil {
		envelope.Fail(c, 500, "INVALID_CODE", err.Error())
		return
	}
	envelope.OK(c, urlshortenerdto.RetrieveResponse{URL: res})
}
