package domain

import "errors"

var ErrNotFound = errors.New("Resource is not found")
var ErrAlreadyRegistered = errors.New("User is already registered")
var ErrInvalidPassword = errors.New("Invalid password")
var ErrDuplicateCreation = errors.New("Duplicate creation")
