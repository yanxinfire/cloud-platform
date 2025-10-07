package api

import (
	"context"
	goerr "errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/swaggo/swag"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type APIServer struct {
	server   *http.Server
	db       *gorm.DB
	addr     string
	certFile string
	keyFile  string
	groups   []func(*gin.RouterGroup)
}

func New(opts ...Option) (*APIServer, error) {
	s := &APIServer{}
	for _, opt := range opts {
		opt(s)
	}
	server := &http.Server{
		Addr:         s.addr,
		Handler:      s.setupRoute(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	server.SetKeepAlivesEnabled(true)
	s.server = server
	return s, nil
}

// LaunchHTTP will start the apiserver
func (s *APIServer) LaunchHTTP(errChan chan<- error) {
	go func() {
		err := s.server.ListenAndServe()
		if err != nil && goerr.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()
}

// LaunchHTTPS will start the apiserver
func (s *APIServer) LaunchHTTPS(errChan chan<- error) {
	go func() {
		if s.certFile == "" || s.keyFile == "" {
			errChan <- errors.New("missing certFile or keyFile")
		}
		err := s.server.ListenAndServeTLS(s.certFile, s.keyFile)
		if err != nil && goerr.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()
}

// Shutdown will close the apiserver
func (s *APIServer) Shutdown(ctx context.Context) error {
	logrus.Info("sever shutting down")
	return s.server.Shutdown(ctx)
}

// SwaggerJSON use /swagger.json and /doc.json 404
func (s *APIServer) SwaggerJSON(c *gin.Context) {
	path := c.Param("any")
	switch path {
	case "/doc.json":
		c.String(404, "404 page not found")
	case "/swagger.json":
		c.Header("Content-Type", "application/json")
		doc, err := swag.ReadDoc()
		if err != nil {
			panic(err)
		}
		c.String(200, doc)
	default:
		return
	}
	c.Abort()
}
