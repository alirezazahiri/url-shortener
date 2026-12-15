package urlshortenerhandler

import (
	"url-shortener/internal/delivery"

	"github.com/gin-gonic/gin"
)

type URLShortenerHandler struct {
	server *delivery.Server
}

func New(srv *delivery.Server) *URLShortenerHandler {
	return &URLShortenerHandler{
		server: srv,
	}
}

func (ush *URLShortenerHandler) RegisterRoutes() {
	rg := ush.server.RegisterRouteGroup("shortener/v1")
	rg.POST("", ush.shorten)
	rg.GET("", ush.retrieve)
}

func (ush *URLShortenerHandler) shorten(ctx *gin.Context) {
	// TODO: implement me
	ctx.JSON(501, gin.H{"message": "not implemented yet"})
}

func (ush *URLShortenerHandler) retrieve(ctx *gin.Context) {
	// TODO: implement me
	ctx.JSON(501, gin.H{"message": "not implemented yet"})
}
