package ram

import (
	"codeproccessor/domain"
	"codeproccessor/session"
	"slices"
	"sync"
	"time"
)

var _ session.Provider = (*MemoryProvider)(nil)

type MemoryProvider struct {
	lock     sync.RWMutex
	sessions map[string]*domain.Session
	list     []*domain.Session
}

func NewMemoryProvider() *MemoryProvider {
	return &MemoryProvider{
		list:     make([]*domain.Session, 0),
		sessions: make(map[string]*domain.Session, 0)}
}

func (pder *MemoryProvider) SessionInit(sid string) (*domain.Session, error) {
	pder.lock.Lock()
	defer pder.lock.Unlock()

	newsess := domain.NewSession(sid)
	pder.list = append(pder.list, newsess)
	pder.sessions[sid] = newsess
	return newsess, nil
}

func (pder *MemoryProvider) SessionRead(sid string) (*domain.Session, error) {
	pder.lock.RLock()
	defer pder.lock.RUnlock()

	if sess, ok := pder.sessions[sid]; ok {
		return sess, nil
	}
	return nil, domain.ErrNotFound
}

func (pder *MemoryProvider) SessionDestroy(sid string) error {
	pder.lock.Lock()
	defer pder.lock.Unlock()

	if sess, ok := pder.sessions[sid]; ok {
		delete(pder.sessions, sid)
		pder.list = slices.DeleteFunc(pder.list, func(s *domain.Session) bool {
			return s == sess
		})
		return nil
	}
	return nil
}

func (pder *MemoryProvider) SessionGC(maxlifetime time.Duration) {
	pder.lock.Lock()
	defer pder.lock.Unlock()

	for {
		if len(pder.list) == 0 {
			break
		}
		sess := pder.list[0]
		if sess == nil {
			break
		}
		if time.Since(sess.TimeAccessed()) <= maxlifetime {
			return
		}

		delete(pder.sessions, sess.SessionID())
		pder.list = pder.list[1:]
	}
}
