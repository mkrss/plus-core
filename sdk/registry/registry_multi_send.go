package registry

import (
	"github.com/mkrss/plus-core/core/v2/send"
)

type SenderRegistry struct {
	registry[send.ISender[send.ISendMsg]]
}
