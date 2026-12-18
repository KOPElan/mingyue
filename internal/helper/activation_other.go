//go:build !linux

package helper

import "net"

func systemdActivatedListener() (net.Listener, bool, error) {
	return nil, false, nil
}
