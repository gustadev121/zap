package helpers

import (
	"runtime"
	"strings"
)

var ARCH = map[string][]string{
	"amd64": {"x86_64", "x86-64", "amd64", "x64"},
	"386":   {"i386", "i686"},
	"arm":   {"armhf", "armv7l", "armv7", "armv6l", "armv6", "arm"},
	"arm64": {"aarch64", "arm64"},
}

func HasArch(name string) bool {
	lowerName := strings.ToLower(name)
	arch := ARCH[runtime.GOARCH]
	for i := range arch {
		token := arch[i]
		if !strings.Contains(lowerName, token) {
			continue
		}
		// "arm" is a substring of "arm64", which is a different architecture.
		if token == "arm" && strings.Contains(lowerName, "arm64") {
			continue
		}
		return true
	}
	return false
}
