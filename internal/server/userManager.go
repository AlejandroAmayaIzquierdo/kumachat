package server

type UserManager struct {
	index int
	users map[string]*User // by nick name
}

func (manager *UserManager) Add(user *User) error {

	if user.Nick == "" {
		return ErrNoNickName
	}

	if user.UserName == "" {
		return ErrNoUserName
	}

	_, exist := manager.users[user.Nick]

	if exist {
		return ErrNickAlreadyUsed
	}
	user.Id = manager.index
	manager.index++

	manager.users[user.Nick] = user

	return nil
}

func (manager *UserManager) GetByNickName(nick string) *User {
	return manager.users[nick]
}
