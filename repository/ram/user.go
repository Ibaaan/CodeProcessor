package ram

import (
	"codeproccessor/domain"
	"codeproccessor/service"
	"sync"
)

var _ service.UserRepository = (*UserRepository)(nil)

type UserRepository struct {
	lock *sync.Mutex
	data map[string]*domain.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{lock: &sync.Mutex{}, data: make(map[string]*domain.User, 0)}
}

func (u *UserRepository) CreateUser(
	username string,
	hashedPassword []byte,
) (*domain.User, error) {
	u.lock.Lock()
	defer u.lock.Unlock()

	if _, ok := u.data[username]; ok {
		return nil, domain.ErrDuplicateCreation
	}

	user := &domain.User{
		Id:         generateId(),
		Name:       username,
		HashedPass: hashedPassword}
	u.data[username] = user
	return user, nil
}

func (u *UserRepository) FindUser(username string) (*domain.User, error) {
	u.lock.Lock()
	defer u.lock.Unlock()

	if user, ok := u.data[username]; ok {
		return user, nil
	}
	return nil, domain.ErrNotFound
}

var globalIdx uint64 = 0

func generateId() uint64 {
	globalIdx++
	return globalIdx
}
