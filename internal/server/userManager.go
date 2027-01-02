package server

import (
	"uuid"
)

type UserManager struct {
	users    map[uuid.UUID]*User // by internal id
	channels map[string]*Channel // Map of channels by name
}

func NewUserManager() *UserManager {
	return &UserManager{users: map[uuid.UUID]*User{}, channels: map[string]*Channel{}}
}

func (manager *UserManager) Add(user *User) error {

	if user.Nick == "" {
		return ErrNoNickName
	}

	if user.UserName == "" {
		return ErrNoUserName
	}

	_, exist := manager.users[user.Id]

	if exist {
		return ErrNickAlreadyUsed
	}

	manager.users[user.Id] = user

	return nil
}
func (manager *UserManager) Quit(user *User) {
	delete(manager.users, user.Id)
}

func (manager *UserManager) JoinChannel(channel string, user *User) {
	_, exist := manager.channels[channel]

	if !exist {
		manager.channels[channel] = NewChannel(channel)
	}

	manager.channels[channel].clients[user.Id] = user

	user.channels[channel] = manager.channels[channel]
}

func (manager *UserManager) PartChannel(channel string, user *User) error {
	cur_channel, exist := manager.channels[channel]

	if !exist {
		return ErrNoSuchChannel
	}

	_, user_on_channel := cur_channel.clients[user.Id]
	if !user_on_channel {
		return ErrNotOnChannel
	}
	delete(cur_channel.clients, user.Id) // Deleted from channel
	delete(user.channels, channel)       // delete channel ref from user data

	if cur_channel.ChannelEmpty() {
		delete(manager.channels, channel)
	}

	return nil
}

func (manager *UserManager) GetByNickName(nick string) *User {
	for _, user := range manager.users {
		if user.Nick == nick {
			return user
		}
	}

	return nil
}

func (manager *UserManager) GetByChannel(channel string) []*User {
	val, exist := manager.channels[channel]

	if !exist {
		//TODO return error
		return []*User{}
	}
	arr := []*User{}
	for _, v := range val.clients {
		arr = append(arr, v)
	}
	return arr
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
	if val, ok := manager.channels[channel]; ok {
		return len(val.clients)
	}

	return 0
}

func (manager *UserManager) GetAllChannels() map[string]*Channel {
	return manager.channels
}
