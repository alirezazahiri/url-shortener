package delivery

import (
	"fmt"
	"url-shortener/internal/config"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg         config.Config
	router      *gin.Engine
	routerGroup *gin.RouterGroup
	v           string
}

func NewServer(cfg config.Config, version string) *Server {
	router := gin.Default()
	routeGroup := router.Group(version)
	srv := &Server{
		cfg:         cfg,
		router:      router,
		routerGroup: routeGroup,
		v:           version,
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
	s.routerGroup.GET("/healthcheck", Healthcheck)

	addr := fmt.Sprintf(":%d", s.cfg.HTTPServer.Port)

	if err := s.router.Run(addr); err != nil {
		panic("failed to start the server on port")
	}
}

func (s *Server) RegisterRouteGroup(basepath string, handlers ...gin.HandlerFunc) *gin.RouterGroup {
	return s.routerGroup.Group(basepath, handlers...)
}
