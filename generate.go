package example

import (
	_ "github.com/ogen-go/ogen"
)

//go:generate go run github.com/ogen-go/ogen/cmd/ogen@a794ac8 -v --clean --config generate_config.yaml --target . -package example openapi.yaml
