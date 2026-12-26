package glicol

import "sync"

// memo keeps what was made last of a few askings, the newest first: making
// a set ready asks for the same several times over.
type memo[K comparable, V any] struct {
	sync.Mutex
	most int
	keys []K
	made []V
}

func (m *memo[K, V]) had(k K) (v V, ok bool) {
	m.Lock()
	defer m.Unlock()
	for i, was := range m.keys {
		if was == k {
			v = m.made[i]
			copy(m.keys[1:i+1], m.keys[:i])
			copy(m.made[1:i+1], m.made[:i])
			m.keys[0], m.made[0] = k, v
			return v, true
		}
	}
	return v, false
}

func (m *memo[K, V]) keep(k K, v V) {
	m.Lock()
	defer m.Unlock()
	if len(m.keys) < m.most {
		var nk K
		var nv V
		m.keys, m.made = append(m.keys, nk), append(m.made, nv)
	}
	copy(m.keys[1:], m.keys)
	copy(m.made[1:], m.made)
	m.keys[0], m.made[0] = k, v
}

// of is what make makes for k, or made for it before.
func (m *memo[K, V]) of(k K, make func() V) V {
	if v, had := m.had(k); had {
		return v
	}
	v := make()
	m.keep(k, v)
	return v
}
