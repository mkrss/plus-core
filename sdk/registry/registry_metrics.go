package registry

import metrics "github.com/mkrss/gf-metrics"

type MetricsRegistry struct {
	registry[*metrics.Monitor]
}
