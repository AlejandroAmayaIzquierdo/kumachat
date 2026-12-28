package server

type UserManager struct {
	index int
	users map[string]*User // by nick name
	// TODO organize a bit may a map by channel it will be better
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

func (manager *UserManager) Quit(user *User) {
	delete(manager.users, user.Nick)
}

func (manager *UserManager) GetByNickName(nick string) *User {
	return manager.users[nick]
}

func (manager *UserManager) GetByChannel(channel string) []*User {
	var groupedUsers []*User
	for _, user := range manager.users {
		if user.channel != channel {
			continue
		}

		groupedUsers = append(groupedUsers, user)
	}

	return groupedUsers
}

func (manager *UserManager) GetNicksByChannel(channel string) []string {
	users := manager.GetByChannel(channel)
	var nicks []string

	for _, user := range users {
		if !user.Authenticated || user.Authenticating {
			continue
		}
		nicks = append(nicks, user.Nick)
	}

	return nicks
}

func (manager *UserManager) GetCountByChannel(channel string) int {
	users := manager.GetByChannel(channel)

	return len(users)
}

func (manager *UserManager) GetAllChannels() map[string]int {
	channels := map[string]int{}

	for _, user := range manager.users {
		if user.channel == "" {
			continue
		}
		_, ok := channels[user.channel]
		if ok {
			channels[user.channel] += 1
		} else {
			channels[user.channel] = 1
		}
	}
	return channels
}
