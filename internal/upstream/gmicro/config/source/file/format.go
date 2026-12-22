package file

import (
	"strings"

	"github.com/micro-community/micro/v6/internal/upstream/gmicro/config/encoder"
)

func format(p string, e encoder.Encoder) string {
	parts := strings.Split(p, ".")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return e.String()
}
