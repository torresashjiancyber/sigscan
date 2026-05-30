// Package credhelper provides a stub implementation for Alibaba Cloud ACR credential helper
// This stub is used to remove the tjfoc/gmsm dependency chain since Aliyun ACR is not supported
// by sigscan (only Azure ACR, AWS ECR, Google GCR/GAR are supported)
package credhelper

import (
	"io"
)

// ACRHelper is a stub implementation for Alibaba Cloud ACR credential helper
type ACRHelper struct{}

// NewACRHelper returns a new stub ACR helper
func NewACRHelper() *ACRHelper {
	return &ACRHelper{}
}

// WithLoggerOut sets the logger output (stub implementation)
func (h *ACRHelper) WithLoggerOut(w io.Writer) *ACRHelper {
	return h
}

// Get returns empty credentials (Aliyun ACR not supported)
func (h *ACRHelper) Get(serverURL string) (string, string, error) {
	return "", "", nil
}
