package grpcimpl

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/alttpo/snes-devices/protos/sni"
	"google.golang.org/grpc"
)

func TestFilesAreNotWrittenToTheLog(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)

	// a send that fails, as the log sees it:
	_, _ = logTimingInterceptor(context.Background(),
		&sni.PutFileRequest{Uri: "fxpaklink://sd2snes.local:23074", Path: "/game.sfc", Data: bytes.Repeat([]byte("GAME"), 1024)},
		&grpc.UnaryServerInfo{Server: &DeviceFilesystem{}, FullMethod: "/DeviceFilesystem/PutFile"},
		func(context.Context, interface{}) (interface{}, error) { return nil, errors.New("radio_active") })

	line := out.String()
	for _, want := range []string{`path:"/game.sfc"`, "data:(4096 bytes)", "err=`radio_active`"} {
		if !strings.Contains(line, want) {
			t.Errorf("the line lacks %q: %s", want, line)
		}
	}
	if strings.Contains(line, "GAME") {
		t.Errorf("the file is in the log: %.200s", line)
	}

	got := (&DeviceFilesystem{}).MethodResponseString("/DeviceFilesystem/GetFile",
		&sni.GetFileResponse{Path: "/game.sfc", Size: 4, Data: []byte("GAME")})
	if strings.Contains(got, "GAME") || !strings.Contains(got, "data:(4 bytes)") {
		t.Errorf("got %s", got)
	}
}
