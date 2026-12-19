package fxpaklink

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// recommendedVersion is the oldest Link software that is recommended. Older Links work, but some requests
// make them close the connection (1.0.0 does so for a folder that already exists).
var recommendedVersion = [3]int{1, 1, 0}

var (
	versionsMu sync.Mutex
	// versions is the Link software last seen at each address, so that it is logged once, and again when the
	// Link is updated.
	versions = map[string]string{}
	// firmwares is the firmware of the cartridge behind each address, while there is one there.
	firmwares = map[string]string{}
)

// noteFirmware keeps the firmware version from a reply to Info, whose first entry it is.
func noteFirmware(hostPort string, info []string) {
	if len(info) == 0 {
		return
	}
	v := strings.TrimSpace(info[0])
	if r := []rune(v); len(r) > 40 {
		v = string(r[:40])
	}
	if v == "" {
		return
	}
	versionsMu.Lock()
	seen := firmwares[hostPort] == v
	firmwares[hostPort] = v
	versionsMu.Unlock()
	if !seen {
		log.Printf("%s: the cartridge at %s has firmware %s\n", driverName, hostPort, v)
	}
}

func firmwareOf(hostPort string) string {
	versionsMu.Lock()
	defer versionsMu.Unlock()
	return firmwares[hostPort]
}

// forgetFirmware is for a cartridge that is gone: it may come back updated.
func forgetFirmware(hostPort string) {
	versionsMu.Lock()
	defer versionsMu.Unlock()
	delete(firmwares, hostPort)
}

// noteLinkVersion logs which Link software answers at hostPort, and tells people when it is older than
// recommended. version is the Link's answer to AppVersion, such as "sd2snes-link 1.1.0b18".
func noteLinkVersion(hostPort, version string) {
	versionsMu.Lock()
	seen := versions[hostPort] == version
	versions[hostPort] = version
	versionsMu.Unlock()
	if seen {
		return
	}

	log.Printf("%s: %s runs %s\n", driverName, hostPort, version)
	if v, ok := parseVersion(version); ok && older(v, recommendedVersion) {
		notify("Please update the Link",
			fmt.Sprintf("The Link at %s runs version %s. Version %d.%d.%d or newer is recommended: update it from its web page, http://%s",
				hostName(hostPort), versionNumber(version),
				recommendedVersion[0], recommendedVersion[1], recommendedVersion[2], hostName(hostPort)))
	}
}

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

// versionNumber is the number in an AppVersion answer: its last word.
func versionNumber(version string) string {
	f := strings.Fields(version)
	if len(f) == 0 {
		return ""
	}
	return f[len(f)-1]
}

// parseVersion reads major.minor.patch from an AppVersion answer such as "sd2snes-link 1.1.0b18". Only the
// Link's own answer counts: other servers number their versions in their own way.
func parseVersion(version string) (v [3]int, ok bool) {
	if !strings.HasPrefix(strings.ToLower(version), "sd2snes-link ") {
		return v, false
	}
	m := versionPattern.FindStringSubmatch(versionNumber(version))
	if m == nil {
		return v, false
	}
	for i := range v {
		v[i], _ = strconv.Atoi(m[i+1])
	}
	return v, true
}

func older(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
