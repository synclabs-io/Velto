package value_objects

import (
	"errors"

	"github.com/google/uuid"
)

type IDv7 struct {
	value uuid.UUID
}

func GenerateIDv7() IDv7 {
	return IDv7{
		value: uuid.Must(uuid.NewV7()),
	}
}

func RestoreIDv7(id uuid.UUID) (IDv7, error) {
	if id == uuid.Nil || id.Version() != 7 {
		return IDv7{}, errors.New("некорректный UUIDv7 пользователя")
	}

	return IDv7{value: id}, nil
}

func (i IDv7) UUID() uuid.UUID {
	return i.value
}

func (i IDv7) String() string {
	return i.value.String()
}
