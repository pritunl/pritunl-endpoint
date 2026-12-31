package utils

import (
	"github.com/pritunl/tools/errors"
)

type CommandError struct {
	errors.StackError
}

type IoError struct {
	errors.StackError
}
