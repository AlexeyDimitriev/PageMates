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
