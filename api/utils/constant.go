package utils

const (
	// RootPath indicates url root path
	RootPath = "/api"
	// APIVersion indicates version of api
	APIVersion = "v1"
	// ModuleName indicates module name
	ModuleName = "cloud-platform"
)

// Header Keys
const (
	// ContextKey is used as key to set/get context.
	ContextKey = "context"

	// ContentTypeJSON : json
	ContentTypeJSON = "application/json"

	// HeaderClientIP is the real IP of the remote client
	HeaderClientIP = "clientIP"
)

// ContextKeyType defining the context key type for the middleware
type ContextKeyType string

const (
	// ServiceLogFields shared key service log fields
	ServiceLogFields ContextKeyType = "ServiceLogFields"

	// HeaderRequestID is used as key to set/get request id.
	HeaderRequestID ContextKeyType = "cloud-platform-request-id"
)
