package api

import (
	"github.com/gin-gonic/gin"
)

type Option func(s *Server)

func WithGinGroups(ginGroups ...func(*gin.RouterGroup)) Option {
	return func(s *Server) {
		s.groups = ginGroups
	}
}

func WithAddress(addr string) Option {
	return func(s *Server) {
		s.addr = addr
	}
}

func WithTLS(certFile string, keyFile string) Option {
	return func(s *Server) {
		s.certFile = certFile
		s.keyFile = keyFile
	}
}
