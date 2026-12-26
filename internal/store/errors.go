package store

import "errors"

var ErrUserAlreadyUsed = errors.New("User already exist on the database")
