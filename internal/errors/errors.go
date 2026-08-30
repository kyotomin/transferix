package errors

import "errors"

var (
	SerializeError   = errors.New("unable to serialize data")
	DeserializeError = errors.New("unable to deserialize data")
)
