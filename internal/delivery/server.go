package delivery

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"url-shortener/internal/config"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg         config.Config
	router      *gin.Engine
	routerGroup *gin.RouterGroup
	v           string
	httpServer  *http.Server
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

func (s *Server) Start(stop context.CancelFunc) {
	s.routerGroup.GET("/healthcheck", Healthcheck)

	addr := fmt.Sprintf(":%d", s.cfg.HTTPServer.Port)

	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Printf("HTTP server failed %v", err)
		stop()
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) RegisterRouteGroup(basepath string, handlers ...gin.HandlerFunc) *gin.RouterGroup {
	return s.routerGroup.Group(basepath, handlers...)
}
