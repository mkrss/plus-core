package registry

import "github.com/mkrss/plus-core/core/v2/cron"

type CrontabRegistry struct {
	registry[cron.ICron]
}
