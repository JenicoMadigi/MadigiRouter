//go:build windows

package client

import (
	"strings"
	"syscall"
	"unsafe"
)

var (
	otaAdvapi32         = syscall.NewLazyDLL("advapi32.dll")
	otaRegOpenKeyExW    = otaAdvapi32.NewProc("RegOpenKeyExW")
	otaRegQueryValueExW = otaAdvapi32.NewProc("RegQueryValueExW")
	otaRegCloseKey      = otaAdvapi32.NewProc("RegCloseKey")
)

const (
	otaHKLM          = syscall.Handle(0x80000002)
	otaKeyQueryValue = 0x0001
	otaKeyWow64_64   = 0x0100
	otaRegSZ         = 1
	otaRegExpandSZ   = 2
	otaMoreData      = 234
)

// otaReadRegistryString reads one string value of HKLM\subkey.
func otaReadRegistryString(subkey, name string) string {
	keyPath, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return ""
	}
	var key syscall.Handle
	r, _, _ := otaRegOpenKeyExW.Call(uintptr(otaHKLM), uintptr(unsafe.Pointer(keyPath)), 0, otaKeyQueryValue|otaKeyWow64_64, uintptr(unsafe.Pointer(&key)))
	if r != 0 {
		return ""
	}
	defer otaRegCloseKey.Call(uintptr(key))
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var valueType uint32
	var size uint32
	r, _, _ = otaRegQueryValueExW.Call(uintptr(key), uintptr(unsafe.Pointer(valueName)), 0, uintptr(unsafe.Pointer(&valueType)), 0, uintptr(unsafe.Pointer(&size)))
	if r != 0 && r != otaMoreData {
		return ""
	}
	if size == 0 || size > 64<<10 {
		return ""
	}
	buf := make([]byte, size+2)
	r, _, _ = otaRegQueryValueExW.Call(uintptr(key), uintptr(unsafe.Pointer(valueName)), 0, uintptr(unsafe.Pointer(&valueType)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return ""
	}
	if valueType != otaRegSZ && valueType != otaRegExpandSZ {
		return ""
	}
	u16 := make([]uint16, 0, size/2)
	for i := 0; i+1 < len(buf); i += 2 {
		c := uint16(buf[i]) | uint16(buf[i+1])<<8
		if c == 0 {
			break
		}
		u16 = append(u16, c)
	}
	return strings.TrimSpace(syscall.UTF16ToString(u16))
}

// detectIdentity reads the SMBIOS strings Windows keeps in the registry.
func detectIdentity() Identity {
	const bios = `HARDWARE\DESCRIPTION\System\BIOS`
	const info = `SYSTEM\CurrentControlSet\Control\SystemInformation`
	first := func(name string) string {
		if v := otaReadRegistryString(bios, name); v != "" {
			return v
		}
		return otaReadRegistryString(info, name)
	}
	id := Identity{
		SystemManufacturer: first("SystemManufacturer"),
		SystemModel:        first("SystemProductName"),
		SystemSku:          first("SystemSKU"),
		BaseBoardProduct:   first("BaseBoardProduct"),
		SerialNumber:       first("SystemSerialNumber"),
	}
	if id.SystemManufacturer == "" {
		id.SystemManufacturer = "Unknown"
	}
	return id
}
