package backend

import (
	"context"

	"example.com/devflow/internal/devdoctor/protocol"
)

type Backend interface {
	Diagnose(
		ctx context.Context,
		request protocol.Request,
	) (protocol.Response, error)
}

var _ Backend = Fixture{}
var _ Backend = Process{}
