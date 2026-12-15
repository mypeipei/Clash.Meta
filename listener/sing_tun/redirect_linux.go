//go:build linux && !android

package sing_tun

import tun "github.com/metacubex/sing-tun"

const supportRedirect = true

func newAutoRedirect(options tun.AutoRedirectOptions) (tun.AutoRedirect, error) {
	return tun.NewAutoRedirect(options)
}
