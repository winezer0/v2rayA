package conf

import (
	"fmt"
	"net"
)

func normalizeLocalAuthConfig(params *Params) (bool, error) {
	if !params.LocalAuthBypass {
		return false, nil
	}
	if params.Socket != "" {
		return false, fmt.Errorf("local auth bypass cannot be used with a Unix socket")
	}
	_, port, err := net.SplitHostPort(params.Address)
	if err != nil {
		return false, fmt.Errorf("invalid TCP listening address %q: %w", params.Address, err)
	}
	address := net.JoinHostPort("127.0.0.1", port)
	changed := params.Address != address
	params.Address = address
	return changed, nil
}
