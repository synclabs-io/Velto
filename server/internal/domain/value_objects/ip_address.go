package value_objects

import (
	"errors"
	"net/netip"
)

type IPAddress struct {
	value netip.Addr
}

func NewIPAddress(value string) (IPAddress, error) {
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return IPAddress{}, errors.New("некорректный IP-адрес")
	}

	return IPAddress{value: addr.Unmap()}, nil
}

func (ip IPAddress) String() string {
	return ip.value.String()
}
