package registry

import (
	"github.com/mkrss/plus-core/core/v2/task"
)

type TaskServiceRegistry struct {
	registry[task.TasksService]
}
