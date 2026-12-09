//go:build cgo && nox11

package wallutils

import "errors"

var errNoX11 = errors.New("built without X11 support")

func XCanConnect() bool {
	return false
}

func XInfo() (string, error) {
	return "", errNoX11
}

func XMonitors(IDs, widths, heights, wDPIs, hDPIs *[]uint) error {
	return errNoX11
}
