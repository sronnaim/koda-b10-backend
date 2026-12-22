package a2id

import "errors"

var ErrInvalidFormat = errors.New("invalid hash format")
var ErrWrongAlgorithm = errors.New("wrong algorithm used")
var ErrMismatchedVersion = errors.New("mismatched argon2id version")
var ErrInvalidConfig = errors.New("invalid config")
var ErrInvalidEncoding = errors.New("invalid encoding")
var ErrMismatchedHash = errors.New("mismatched hash")
