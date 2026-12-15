//go:build !linux || android

package sing_tun

import (
	"errors"

	tun "github.com/metacubex/sing-tun"
)

const supportRedirect = false

func newAutoRedirect(options tun.AutoRedirectOptions) (tun.AutoRedirect, error) {
	return nil, errors.New("auto-redirect is unsupported on this platform")
}
