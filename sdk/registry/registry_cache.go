package registry

import (
	cacheLib "github.com/mkrss/plus-core/core/v2/cache"
)

type CacheRegistry struct {
	registry[cacheLib.ICache]
}
