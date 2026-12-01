package domain

import "time"

const (
	UserIdKey int = iota
	SessionKey
)

type Session struct {
	sid          string
	timeAccessed time.Time
	data         map[any]any
}

func NewSession(sid string) *Session {
	return &Session{
		sid:          sid,
		timeAccessed: time.Now(),
		data:         make(map[any]any, 0)}
}

func (s *Session) Set(key, value any) {
	s.data[key] = value
}

func (s *Session) Get(key any) any {
	if v, ok := s.data[key]; ok {
		return v
	}
	return nil
}

func (s *Session) Delete(key any) {
	delete(s.data, key)
}

func (s *Session) SessionID() string {
	return s.sid
}

func (s *Session) TimeAccessed() time.Time {
	return s.timeAccessed
}

func (s *Session) UpdateTimeAccess() {
	s.timeAccessed = time.Now()
}
