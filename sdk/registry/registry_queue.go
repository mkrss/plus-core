package registry

import queueLib "github.com/mkrss/plus-core/core/v2/queue"

type QueueRegistry struct {
	registry[queueLib.IQueue]
}
