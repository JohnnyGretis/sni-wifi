package fxpaklink

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/alttpo/snes-devices/devices"
	"github.com/alttpo/snes-devices/protos/sni"
)

func (d *Device) ReadDirectory(ctx context.Context, path string) ([]devices.DirEntry, error) {
	if path == "" {
		path = "/"
	}

	var results []string
	err := d.do(ctx, "list "+path, true, func(c *client) (err error) {
		results, err = c.call("List", path)
		return
	})
	if err != nil {
		return nil, err
	}

	// the reply is a flat list of (type, name) pairs, with type 0 for a directory and 1 for a file:
	if len(results)%2 != 0 {
		return nil, fmt.Errorf("%s: list: malformed reply", driverName)
	}
	entries := make([]devices.DirEntry, 0, len(results)/2)
	for i := 0; i < len(results); i += 2 {
		entryType := sni.DirEntryType_File
		if results[i] == "0" {
			entryType = sni.DirEntryType_Directory
		}
		entries = append(entries, devices.DirEntry{Name: results[i+1], Type: entryType})
	}
	return entries, nil
}

// MakeDirectory creates a folder. The Link reports a refused MakeDir by closing the connection, and everything else
// that shares that connection (SNI keeps one for all its clients) loses it too. Asking for a folder that already
// exists is common (send_file asks for /.sni every time), so look first and answer here.
func (d *Device) MakeDirectory(ctx context.Context, path string) error {
	trimmed := strings.TrimRight(path, "/")
	if i := strings.LastIndex(trimmed, "/"); i >= 0 && i+1 < len(trimmed) {
		parent, name := trimmed[:i], trimmed[i+1:]
		if parent == "" {
			parent = "/"
		}
		entries, err := d.ReadDirectory(ctx, parent)
		if err != nil {
			return err
		}
		for _, e := range entries {
			// the card is FAT: names are not case sensitive.
			if strings.EqualFold(e.Name, name) {
				return devices.DeviceNonFatal(fmt.Sprintf("%s: %q already exists", driverName, path), nil)
			}
		}
	}
	return d.command(ctx, "MakeDir", path)
}

func (d *Device) RemoveFile(ctx context.Context, path string) error {
	return d.command(ctx, "Remove", path)
}

// RenameFile renames within a folder. The Link refuses a new name that is in another folder, which file
// managers ask for when something is dragged onto a folder.
func (d *Device) RenameFile(ctx context.Context, path, newFilename string) error {
	if strings.ContainsAny(newFilename, `/\`) {
		// answered here, because the Link's own reason can be lost when it closes the connection.
		return devices.DeviceNonFatal(fmt.Sprintf(
			"%s: the Wi-Fi link cannot move %q to another folder; copy it to the computer and send it to that folder instead",
			driverName, path), nil)
	}
	return d.command(ctx, "Rename", path, newFilename)
}

func (d *Device) BootFile(ctx context.Context, path string) error {
	return d.command(ctx, "Boot", path)
}

func (d *Device) PutFile(
	ctx context.Context,
	path string,
	size uint32,
	r io.Reader,
	progress devices.ProgressReportFunc,
) (n uint32, err error) {
	err = d.do(ctx, "put file "+path, false, func(c *client) error {
		if err := c.send("PutFile", spaceSNES, path, hexOperand(size)); err != nil {
			return err
		}
		if err := c.awaitRefusal(); err != nil {
			return err
		}
		if progress != nil {
			progress(0, size)
		}

		buf := make([]byte, sendChunkSize)
		for n < size {
			chunk := buf[:min(uint32(len(buf)), size-n)]
			if _, err := io.ReadFull(r, chunk); err != nil {
				return fmt.Errorf("reading the source after %d of %d bytes: %w", n, size, err)
			}
			if err := c.sendBinary(chunk); err != nil {
				return err
			}
			n += uint32(len(chunk))
			if progress != nil {
				progress(n, size)
			}
		}

		return c.sync()
	})
	return n, err
}

func (d *Device) GetFile(
	ctx context.Context,
	path string,
	w io.Writer,
	sizeReceived devices.SizeReceivedFunc,
	progress devices.ProgressReportFunc,
) (size uint32, err error) {
	// not repeatable: data may already have been written to w.
	err = d.do(ctx, "get file "+path, false, func(c *client) error {
		results, err := c.call("GetFile", path)
		if err != nil {
			return err
		}
		if len(results) < 1 {
			return errors.New("no file size in the reply")
		}
		size64, err := strconv.ParseUint(results[0], 16, 32)
		if err != nil {
			return fmt.Errorf("bad file size %q: %w", results[0], err)
		}
		size = uint32(size64)

		if sizeReceived != nil {
			sizeReceived(size)
		}
		if progress != nil {
			progress(0, size)
		}

		received := uint32(0)
		return c.readBinary(int(size), func(p []byte) error {
			if _, err := w.Write(p); err != nil {
				return err
			}
			received += uint32(len(p))
			if progress != nil {
				progress(received, size)
			}
			return nil
		})
	})
	return size, err
}
