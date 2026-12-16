package auth

import "github.com/alexedwards/argon2id"

type PasswordHasher struct {
	params *argon2id.Params
}

func NewPasswordHasher(params *argon2id.Params) *PasswordHasher {
	return &PasswordHasher{params: params}
}

func (h *PasswordHasher) Hash(plainPassword string) (string, error) {
	return argon2id.CreateHash(plainPassword, h.params)
}

func (h *PasswordHasher) Verify(plainPassword string, hashPassword string) (bool, error) {
	return argon2id.ComparePasswordAndHash(plainPassword, hashPassword)
}

func (h *PasswordHasher) Decode(hashPassword string) error {
	if _, _, _, err := argon2id.DecodeHash(hashPassword); err != nil {
		return err
	}

	return nil
}
