package spoofdpi

import "runtime"

// Version is the bundled SpoofDPI release (without the leading "v").
const Version = "1.8.2"

// Commit is the short commit SHA for tag v1.8.2 in xvzc/SpoofDPI.
const Commit = "67caeaa"

// MinOS is the MACOSX_DEPLOYMENT_TARGET used when building the bundled macOS
// binaries from the official SpoofDPI source archive so they run on macOS 14+
// (Sonoma, Sequoia, Tahoe) as well as Apple Silicon and Intel Macs.
const MinOS = "14.0"

// SourceTarballSHA256 is the SHA-256 of the official GitHub source archive
// https://github.com/xvzc/SpoofDPI/archive/refs/tags/v1.8.2.tar.gz.
const SourceTarballSHA256 = "8599de6ecd60f4cbd66e67fdff709352686522ae1d5549be11a1e6c5e4236368"

// Arm64Pins holds the SHA-256 of the SpoofDPI v1.8.2 darwin/arm64 binary
// built with MACOSX_DEPLOYMENT_TARGET=14.0.
var Arm64Pins = map[string]string{
	"spoofdpi": "d11dc0a9aaeb5aeebb4bebd39b7dd7b4ec0dcdab88684f45a212e8a66ba92366",
}

// Amd64Pins holds the SHA-256 of the SpoofDPI v1.8.2 darwin/amd64 binary
// built with MACOSX_DEPLOYMENT_TARGET=14.0.
var Amd64Pins = map[string]string{
	"spoofdpi": "6f4ba16689724b78e132e9aea444a5887ebe42adc7215810c7a5405283c1807a",
}

func pinsForArch(arch string) map[string]string {
	var src map[string]string
	switch arch {
	case "arm64":
		src = Arm64Pins
	case "amd64":
		src = Amd64Pins
	default:
		return map[string]string{}
	}
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func currentPins() map[string]string {
	return pinsForArch(runtime.GOARCH)
}
