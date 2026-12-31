package nonce

import (
	"github.com/pritunl/pritunl-endpoint/errortypes"
	"github.com/pritunl/tools/errors"
	"github.com/pritunl/tools/set"
)

var nonces = set.NewSet()

func Validate(nce string) (err error) {
	if nonces.Contains(nce) {
		err = &errortypes.AuthenticationError{
			errors.New("nonce: Duplicate authentication nonce"),
		}
	}

	nonces.Add(nce)

	return
}
