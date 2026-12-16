package interfaces

type PasswordHasher interface {
	Hash(plainPassword string) (string, error)
	Verify(plainPassword string, hashPassword string) (bool, error)
	Decode(hashPassword string) error
}
