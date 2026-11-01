package security

import "github.com/alexedwards/argon2id"

type Argon2Hasher struct{}

func (Argon2Hasher) Hash(password string) (string, error) {
	return argon2id.CreateHash(password, &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	})
}

func (h Argon2Hasher) Verify(password, hash string) (bool, error) {
	if hash == "" {
		_, err := h.Hash(password)
		return false, err
	}
	return argon2id.ComparePasswordAndHash(password, hash)
}
