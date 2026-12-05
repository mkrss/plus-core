package registry

import (
	"github.com/mkrss/plus-core/pkg/v2/ws"
)

type WebSocketRegistry struct {
	registry[*ws.Instance]
}
