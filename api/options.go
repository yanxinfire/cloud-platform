package api

import (
	"github.com/gin-gonic/gin"
)

type Option func(s *APIServer)

func WithGinGroups(ginGroups ...func(*gin.RouterGroup)) Option {
	return func(s *APIServer) {
		s.groups = ginGroups
	}
}

func WithAddress(addr string) Option {
	return func(s *APIServer) {
		s.addr = addr
	}
}

func WithTLS(certFile string, keyFile string) Option {
	return func(s *APIServer) {
		s.certFile = certFile
		s.keyFile = keyFile
	}
}
