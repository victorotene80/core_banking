package http

import (
	"fmt"
	"net/http"
	"strings"
)

type AuthType string

const (
	AuthTypeNone         AuthType = "none"
	AuthTypeBearer       AuthType = "bearer"
	AuthTypeAPIKeyHeader AuthType = "api_key_header"
	AuthTypeBasic        AuthType = "basic"
)

type AuthConfig struct {
	Type AuthType

	Token string

	HeaderName string
	APIKey     string

	Username string
	Password string
}

func applyAuth(req *http.Request, auth AuthConfig) error {
	switch auth.Type {
	case "", AuthTypeNone:
		return nil

	case AuthTypeBearer:
		if strings.TrimSpace(auth.Token) == "" {
			return fmt.Errorf("bearer token is required")
		}
		req.Header.Set("Authorization", "Bearer "+auth.Token)
		return nil

	case AuthTypeAPIKeyHeader:
		if strings.TrimSpace(auth.HeaderName) == "" {
			return fmt.Errorf("api key header name is required")
		}
		if strings.TrimSpace(auth.APIKey) == "" {
			return fmt.Errorf("api key is required")
		}
		req.Header.Set(auth.HeaderName, auth.APIKey)
		return nil

	case AuthTypeBasic:
		if strings.TrimSpace(auth.Username) == "" {
			return fmt.Errorf("basic auth username is required")
		}
		req.SetBasicAuth(auth.Username, auth.Password)
		return nil

	default:
		return fmt.Errorf("unsupported auth type: %s", auth.Type)
	}
}
