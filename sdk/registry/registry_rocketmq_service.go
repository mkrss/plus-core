package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type RocketMqServiceRegistry struct {
	registry[task.RocketMqService]
}
