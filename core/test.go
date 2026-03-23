package core

import (
	"io"
	"log/slog"
)

// ideally i would not want this to ship into release build
func Test() {
	Logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
}
