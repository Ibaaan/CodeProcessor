package domain

import "errors"

var ErrNotFound = errors.New("Resource is not found")
var AlreadyRegistered = errors.New("User is already registered")
var InvalidPassword = errors.New("Invalid password")
