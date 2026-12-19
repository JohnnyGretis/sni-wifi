package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sni/cmd/sni/appversion"
	"sni/cmd/sni/config"
	"strings"
	"time"
)

var (
	Path string
)

func Init() {
	// include microseconds in timestamp, in local time so it matches the clock of the person reading it:
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	// create the log file, named after the local time:
	ts := time.Now().Format("2006-01-02T15:04:05.000")
	ts = strings.ReplaceAll(ts, ":", "-")
	ts = strings.ReplaceAll(ts, ".", "-")
	Path = filepath.Join(config.Dir, fmt.Sprintf("sni-%s-%s-%s-%s.log", runtime.GOOS, runtime.GOARCH, appversion.Version, ts))

	// open the log file for writing:
	logFile, err := os.OpenFile(Path, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("could not open log file '%s' for writing\n", Path)
	}
	// log to both stderr and log file:
	log.SetOutput(io.MultiWriter(consoleOutput(), logFile))

	// first line should be the app version:
	log.Printf(
		"sni-%s-%s %s %s built on %s by %s",
		runtime.GOOS,
		runtime.GOARCH,
		appversion.Version,
		appversion.Commit,
		appversion.Date,
		appversion.BuiltBy)
	log.Printf("logging to '%s'\n", Path)
	// times are local: say which zone, for logs that are shared with people elsewhere:
	log.Printf("times in this log are local, %s\n", time.Now().Format("MST (UTC-07:00)"))
}
