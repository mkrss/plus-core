package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type RabbitMqServiceRegistry struct {
	registry[task.RabbitMqService]
}
