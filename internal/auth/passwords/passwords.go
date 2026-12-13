package passwords

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	MaxLength   = 128
	saltLength  = 16
	memoryKiB   = 19 * 1024
	iterations  = 2
	parallelism = 1
	keyLength   = 32
)

func Hash(password string) (string, error) {
	if utf8.RuneCountInString(password) > MaxLength {
		return "", fmt.Errorf("given password over max length")
	}

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	derivedKey := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, parallelism, keyLength)

	passwordHash := argon2idHash{
		version:     argon2.Version,
		memoryKiB:   memoryKiB,
		iterations:  iterations,
		parallelism: parallelism,
		salt:        salt,
		derivedKey:  derivedKey,
	}

	return encodeArgon2idHash(passwordHash), nil
}

func Verify(password, encodedHash string) bool {
	if utf8.RuneCountInString(password) > MaxLength {
		return false
	}

	// Legacy SHA-256
	if legacyHash, ok := decodeLegacyHash(encodedHash); ok {
		candidateHash := sha256.Sum256([]byte(password))
		return subtle.ConstantTimeCompare(candidateHash[:], legacyHash) == 1
	}

	passwordHash, ok := parseArgon2idHash(encodedHash)
	if !ok {
		return false
	}

	if passwordHash.version != argon2.Version {
		return false
	}

	derivedKey := argon2.IDKey(
		[]byte(password),
		passwordHash.salt,
		passwordHash.iterations,
		passwordHash.memoryKiB,
		passwordHash.parallelism,
		uint32(len(passwordHash.derivedKey)),
	)
	return subtle.ConstantTimeCompare(passwordHash.derivedKey, derivedKey) == 1
}

func NeedsRehash(encodedHash string) bool {
	if _, ok := decodeLegacyHash(encodedHash); ok {
		return true
	}

	parsedHash, ok := parseArgon2idHash(encodedHash)
	if !ok {
		return false
	}

	return parsedHash.memoryKiB != memoryKiB ||
		parsedHash.iterations != iterations ||
		parsedHash.parallelism != parallelism ||
		parsedHash.version != argon2.Version ||
		len(parsedHash.derivedKey) != keyLength
}
