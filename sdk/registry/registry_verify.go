package registry

import (
	"github.com/mkrss/plus-core/pkg/v2/security/auth"
)

type VerifyRegistry struct {
	registry[*auth.Verifier]
}
