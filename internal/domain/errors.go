package domain

import "errors"

var ErrUnauthorized = errors.New("invalid credentials")
var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("user with the given email already exists")
