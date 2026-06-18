// Package errcode holds the domain sentinel errors. Adapters map gorm /
// http / external errors onto these; application / inbound layers use
// errors.Is to make decisions.
package errcode

import "errors"

// ErrUserNotFound is returned by repositories when no row matches the
// requested id.
var ErrUserNotFound = errors.New("user not found")

// ErrUserEmailTaken is returned by the application service when creating
// a user with an email that already exists.
var ErrUserEmailTaken = errors.New("user email already taken")

// ErrInvalidUserInput wraps validation failures for user command fields
// (empty name, invalid email, etc.).
var ErrInvalidUserInput = errors.New("invalid user input")