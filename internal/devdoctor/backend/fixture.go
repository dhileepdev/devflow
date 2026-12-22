package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"example.com/devflow/internal/devdoctor/protocol"
)

const MaxFixtureBytes = 1 << 20

type Fixture struct {
	Path string
}

func (f Fixture) Diagnose(
	ctx context.Context,
	request protocol.Request,
) (protocol.Response, error) {
	var response protocol.Response

	if err := request.Validate(); err != nil {
		return response, err
	}

	if err := ctx.Err(); err != nil {
		return response, err
	}

	info, err := os.Stat(f.Path)
	if err != nil {
		return response, fmt.Errorf(
			"cannot inspect fixture",
		)
	}

	if !info.Mode().IsRegular() ||
		info.Size() > MaxFixtureBytes {

		return response, fmt.Errorf(
			"invalid fixture file",
		)
	}

	file, err := os.Open(f.Path)
	if err != nil {
		return response, fmt.Errorf(
			"cannot open fixture",
		)
	}

	defer file.Close()

	limited := &io.LimitedReader{
		R: file,
		N: MaxFixtureBytes + 1,
	}

	decoder := json.NewDecoder(limited)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&response); err != nil {
		return protocol.Response{},
			fmt.Errorf("invalid fixture JSON")
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		return protocol.Response{},
			fmt.Errorf("unexpected trailing JSON")
	}

	if limited.N == 0 {
		return protocol.Response{},
			fmt.Errorf("fixture exceeds size limit")
	}

	if err := ctx.Err(); err != nil {
		return protocol.Response{}, err
	}

	if err := response.Validate(request); err != nil {
		return protocol.Response{}, err
	}

	return response, nil
}
