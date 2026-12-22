package apierror

import "errors"

var ErrUserNotFound = errors.New("user doesn't exist")
var ErrDuplicateEmail = errors.New("email already used")
