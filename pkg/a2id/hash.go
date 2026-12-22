package a2id

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type HashConfig struct {
	threads uint8
	time    uint32
	memory  uint32
	keyLen  uint32
	saltLen uint32
}

func NewHashConfig(threads uint8, time, memory, keyLen, saltLen uint32) *HashConfig {
	return &HashConfig{
		threads: threads,
		time:    time,
		memory:  memory,
		keyLen:  keyLen,
		saltLen: saltLen,
	}
}

func NewRecommendedHashConfig() *HashConfig {
	return &HashConfig{
		threads: 1,
		time:    2,
		memory:  65536,
		keyLen:  32,
		saltLen: 16,
	}
}

func (h *HashConfig) GenHash(pwd string) string {
	salt := h.genSalt()
	hash := argon2.IDKey([]byte(pwd), salt, h.time, h.memory, h.threads, h.keyLen)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	version := argon2.Version
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", version, h.memory, h.time, h.threads, b64Salt, b64Hash)
}

func (h *HashConfig) genSalt() []byte {
	salt := make([]byte, h.saltLen)
	rand.Read(salt)
	return salt
}

func (h *HashConfig) ComparePwd(hashedPwd, password string) error {
	parts := strings.Split(hashedPwd, "$")

	if len(parts) != 6 {
		return ErrInvalidFormat
	}

	if parts[1] != "argon2id" {
		return ErrWrongAlgorithm
	}

	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return ErrMismatchedVersion
	}

	n, err := fmt.Sscanf(
		parts[3],
		"m=%d,t=%d,p=%d",
		&h.memory,
		&h.time,
		&h.threads,
	)

	if err != nil || n != 3 {
		return ErrInvalidConfig
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return ErrInvalidEncoding
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return ErrInvalidEncoding
	}

	newHash := argon2.IDKey(
		[]byte(password),
		salt,
		h.time,
		h.memory,
		h.threads,
		uint32(len(hash)),
	)

	if subtle.ConstantTimeCompare(hash, newHash) == 0 {
		return ErrMismatchedHash
	}

	return nil
}
