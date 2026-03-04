package utils

import (
	"errors"

	"gorm.io/gorm"
)

// IsRecordNotFoundError checks if the given error is a GORM RecordNotFound error
func IsRecordNotFoundError(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
