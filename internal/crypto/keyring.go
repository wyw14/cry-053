package crypto

import "sync"

type Keyring struct {
	mu     sync.RWMutex
	keys   map[string]string
	active string
}

func NewKeyring() *Keyring { return &Keyring{keys: map[string]string{}} }
func (k *Keyring) Put(id, value string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.keys[id] = value
	if k.active == "" {
		k.active = id
	}
}
func (k *Keyring) SetActive(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, ok := k.keys[id]; !ok {
		return false
	}
	k.active = id
	return true
}
func (k *Keyring) Active() (string, string, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	v, ok := k.keys[k.active]
	return k.active, v, ok
}
