package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type ArgonParams struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

var DefaultArgonParams = &ArgonParams{
	Memory:      64 * 1024, // 64MB
	Iterations:  3,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

// HashPassword generates an Argon2id hash of the password
func HashPassword(password string) (string, error) {
	salt := make([]byte, DefaultArgonParams.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		DefaultArgonParams.Iterations,
		DefaultArgonParams.Memory,
		DefaultArgonParams.Parallelism,
		DefaultArgonParams.KeyLength,
	)

	b64Salt := hex.EncodeToString(salt)
	b64Hash := hex.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		DefaultArgonParams.Memory,
		DefaultArgonParams.Iterations,
		DefaultArgonParams.Parallelism,
		b64Salt,
		b64Hash,
	)

	return encoded, nil
}

// CheckPasswordHash verifies an Argon2id hashed password
func CheckPasswordHash(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, errors.New("invalid hash format")
	}

	var memory, iterations uint32
	var parallelism uint8
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism)
	if err != nil {
		return false, err
	}

	salt, err := hex.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	decodedHash, err := hex.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	hashToCompare := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(decodedHash)))

	if subtle.ConstantTimeCompare(decodedHash, hashToCompare) == 1 {
		return true, nil
	}
	return false, nil
}

// SHA256Hex calculates sha256 hex string of input (for api keys, device tokens)
func SHA256Hex(input string) string {
	h := sha256.New()
	h.Write([]byte(input))
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateRandomHex generates cryptographically secure random hex string of n bytes
func GenerateRandomHex(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// ComputeHMACSHA256 generates HMAC SHA256 signature
func ComputeHMACSHA256(message, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyHMACSHA256 verifies HMAC SHA256 signature using constant-time comparison
func VerifyHMACSHA256(message, signature, secret string) bool {
	expectedSig := ComputeHMACSHA256(message, secret)
	return subtle.ConstantTimeCompare([]byte(expectedSig), []byte(signature)) == 1
}
