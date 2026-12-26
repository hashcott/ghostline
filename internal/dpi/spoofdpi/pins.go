package spoofdpi

import "runtime"

// Version is the bundled SpoofDPI release (without the leading "v").
const Version = "1.8.2"

// TarballSHA256Arm64 is the SHA-256 of spoofdpi_1.8.2_darwin_arm64.tar.gz from
// the official GitHub release.
const TarballSHA256Arm64 = "3b6f9a14b837ab157cb20c9fa36434535a7101067cd866f2e2cbc509061dab09"

// Arm64Pins holds the SHA-256 of the SpoofDPI v1.8.2 darwin/arm64 binary.
var Arm64Pins = map[string]string{
	"spoofdpi": "fba6eebe87468a3d583578e8f3cbcf45781f96e7598482e553d3f8f9c61e0925",
}

func pinsForArch(arch string) map[string]string {
	if arch != "arm64" {
		return map[string]string{}
	}
	out := make(map[string]string, len(Arm64Pins))
	for k, v := range Arm64Pins {
		out[k] = v
	}
	return out
}

func currentPins() map[string]string {
	return pinsForArch(runtime.GOARCH)
}
