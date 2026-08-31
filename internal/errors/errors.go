package errors

import "errors"

var (
	// serialization
	SerializeError   = errors.New("unable to serialize data")
	DeserializeError = errors.New("unable to deserialize data")

	// decryption
	ErrDecryptionFailed = errors.New("decryption failed: invalid key or corrupted data")

	ErrInvalidKey = errors.New("key is not specified or not in 32 byte format")
)
