package registry

import "github.com/mkrss/plus-core/core/v2/bucket"

type StateRegistry struct {
	registry[bucket.IState]
}
