package registry

import (
	"github.com/mkrss/plus-core/pkg/v2/tus"
)

type TusRegistry struct {
	registry[*tus.Uploader]
}
