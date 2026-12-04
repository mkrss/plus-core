package registry

import lockerLib "github.com/mkrss/plus-core/core/v2/locker"

type LockerRegistry struct {
	registry[lockerLib.ILocker]
}
