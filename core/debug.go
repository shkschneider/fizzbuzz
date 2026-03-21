package core

import (
	"os"
)

var Debug = len(os.Getenv("DEBUG")) > 0
