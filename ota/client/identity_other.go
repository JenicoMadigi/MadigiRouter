//go:build !windows

package client

import "runtime"

// detectIdentity names the platform when the machine's BIOS strings are not
// available.
func detectIdentity() Identity {
	return Identity{
		SystemManufacturer: "MAR",
		SystemModel:        runtime.GOOS + "-" + runtime.GOARCH,
	}
}
