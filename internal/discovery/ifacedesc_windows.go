//go:build windows

package discovery

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// ifaceDescriptions maps interface index to adapter description so virtual
// adapters with generic aliases (e.g. "Ethernet 2") are still recognized.
func ifaceDescriptions() map[int]string {
	out := map[int]string{}
	var buf []byte
	l := uint32(15000)
	for {
		buf = make([]byte, l)
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, 0, 0, (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])), &l)
		if err == nil {
			break
		}
		if err != windows.ERROR_BUFFER_OVERFLOW || l <= uint32(len(buf)) {
			return out
		}
	}
	for aa := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])); aa != nil; aa = aa.Next {
		out[int(aa.IfIndex)] = windows.UTF16PtrToString(aa.Description)
	}
	return out
}
