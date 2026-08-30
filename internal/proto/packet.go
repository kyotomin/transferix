package proto

import (
	"bytes"
	"crypto/rand"
	"transferix/internal/errors"
)

const (
	ProtoVersion  byte = 0x01
	TypeData      byte = 0x01
	TypeFileMeta  byte = 0x02
	TypeFileChunk byte = 0x03
)

type Header struct {
	Version byte
	Type    byte
	Nonce   [24]byte
}

func (h *Header) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)

	if _, err := rand.Read(h.Nonce[:]); err != nil {
		return nil, errors.SerializeError
	}

	if err := buf.WriteByte(h.Version); err != nil {
		return nil, err
	}

	if err := buf.WriteByte(h.Type); err != nil {
		return nil, err
	}

	if _, err := buf.Write(h.Nonce[:]); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func Unmarshal(data []byte) (*Header, error) {
	// 26 is nonce size
	if len(data) < 2+24 {
		return nil, errors.DeserializeError
	}

	h := &Header{
		Version: data[0],
		Type:    data[1],
	}
	copy(h.Nonce[:], data[2:2+24])

	return h, nil
}
