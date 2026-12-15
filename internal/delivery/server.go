package delivery

import (
	"fmt"
	"url-shortener/internal/config"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg    config.Config
	router *gin.Engine
}

func NewServer(cfg config.Config) *Server {
	router := gin.Default()
	srv := &Server{
		cfg:    cfg,
		router: router,
	}
	srv.init()
	return srv
}

func (s *Server) init() {
	switch s.cfg.Env {
	case "development":
		gin.SetMode(gin.DebugMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.ReleaseMode)
	}
}

func (s *Server) Start() {
	s.router.GET("/healthcheck", Healthcheck)

	addr := fmt.Sprintf(":%d", s.cfg.HTTPServer.Port)

	if err := s.router.Run(addr); err != nil {
		panic("failed to start the server on port")
	}
}

func (s *Server) RegisterRouteGroup(basepath string, handlers ...gin.HandlerFunc) *gin.RouterGroup {
	return s.router.Group(basepath, handlers...)
}
