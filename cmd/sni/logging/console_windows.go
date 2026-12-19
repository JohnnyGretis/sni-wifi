package logging

import (
	"io"
	"os"
)

func consoleOutput() io.Writer {
	return newConsoleWriter(os.Stderr, 1<<20)
}
