//go:build !windows

package logging

import (
	"io"
	"os"
)

func consoleOutput() io.Writer {
	return os.Stderr
}
