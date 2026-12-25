package zapret2

// nfqws2 is never started on macOS, which also pins only the Lua libraries.
const exeName = "nfqws2"

// Pinned is what the macOS build extracts and verifies.
var Pinned = PinsFor(nil)

func interceptArgs(bool) []string { return nil }
