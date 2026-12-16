package backend

import "sync/atomic"

type Backend struct {
	Addr              string
	ActiveConnections atomic.Int32
}

func LoadBackends(backends []string) []*Backend {
	backend_list := make([]*Backend, len(backends))
	for i, addr := range backends {
		backend_list[i] = &Backend{Addr: addr}
	}
	return backend_list
}

func Selection(list []*Backend) *Backend {
	least := list[0].ActiveConnections.Load()
	winner := list[0]
	for _, b := range list[1:] {
		if b.ActiveConnections.Load() < least {
			least = b.ActiveConnections.Load()
			winner = b
		}
	}
	return winner
}
