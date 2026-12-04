package registry

import (
	"errors"
	"io"
	"sync"
)

var (
	ErrDup = errors.New("registry: duplicate object")
)

const (
	Default = "default"
)

type registry[T any] struct {
	m sync.Map
}

func (r *registry[T]) Register(name string, v T) error {
	if name == "" {
		name = Default
	}
	if _, loaded := r.m.LoadOrStore(name, v); loaded {
		return ErrDup
	}

	return nil
}

func (r *registry[T]) Unregister(name string) {
	_ = r.UnregisterWithError(name)
}

// UnregisterWithError closes the registered value and returns any close error.
func (r *registry[T]) UnregisterWithError(name string) error {
	if name == "" {
		name = Default
	}
	if v, ok := r.m.Load(name); ok {
		var err error
		if closer, ok := v.(io.Closer); ok {
			err = closer.Close()
		}
		r.m.Delete(name)
		return err
	}
	return nil
}

func (r *registry[T]) IsRegistered(name string) bool {
	_, ok := r.m.Load(name)
	return ok
}

func (r *registry[T]) Get(name string) (t T) {
	if name == "" {
		name = Default
	}
	v, _ := r.m.Load(name)
	t, _ = v.(T)
	return
}

func (r *registry[T]) GetAll() (m map[string]T) {
	m = make(map[string]T)
	r.m.Range(func(key, value any) bool {
		k, _ := key.(string)
		v, _ := value.(T)
		m[k] = v
		return true
	})
	return
}
