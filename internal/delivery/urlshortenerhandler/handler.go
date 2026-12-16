package urlshortenerhandler

import (
	"url-shortener/internal/delivery"
	"url-shortener/internal/dto/urlshortenerdto"
	"url-shortener/internal/service/urlshortenersvc"
	"url-shortener/pkg/envelope"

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
	var req urlshortenerdto.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, envelope.ErrorResponse(err))
		return
	}
	// TODO: validate input url
	res, err := ush.svc.Shorten(req.URL)
	if err != nil {
		c.JSON(500, envelope.ErrorResponse(err))
		return
	}
	c.JSON(201, envelope.SuccessResponse(urlshortenerdto.ShortenResponse{Code: res}))
}

func (ush *URLShortenerHandler) retrieve(c *gin.Context) {
	code := c.Param("code")
	// !NOTE: this seems unnecessary and I'm aware of it
	req := urlshortenerdto.RetrieveRequest{
		Code: code,
	}
	res, err := ush.svc.Retrieve(req.Code)
	if err != nil {
		c.JSON(500, envelope.ErrorResponse(err))
		return
	}
	c.JSON(200, envelope.SuccessResponse(urlshortenerdto.RetrieveResponse{URL: res}))
}
