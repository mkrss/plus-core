package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type MemoryServiceRegistry struct {
	registry[task.MemoryService]
}
