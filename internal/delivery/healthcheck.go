package delivery

import (
	"url-shortener/pkg/envelope"

	"github.com/gin-gonic/gin"
)

func Healthcheck(c *gin.Context) {
	envelope.OK(c, map[string]any{
		"message": "up and running",
	})
}
