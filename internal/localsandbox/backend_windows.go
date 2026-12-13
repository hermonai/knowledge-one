//go:build windows

package localsandbox

import (
	"github.com/hermon/knowledge-one/internal/localsandbox/core"
	"github.com/hermon/knowledge-one/internal/localsandbox/winhost"
)

func NewBackend() (core.Backend, error) { return winhost.New() }
