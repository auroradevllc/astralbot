package platform

import (
	"context"

	"github.com/auroradevllc/astral/v3"
)

type Platform interface {
	// Me returns the user the platform operates as
	Me() (astral.User, error)

	// Open will open any connections the platform requires
	Open(context.Context) error
}
