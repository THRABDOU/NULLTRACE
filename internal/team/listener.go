package team

import (
	"net"
	"net/netip"
	"sync"
)

// Reject off-subnet peers before the TLS handshake and bound accepted sockets,
// including connections that have not yet submitted an invitation.
type viewerListener struct {
	net.Listener
	subnet netip.Prefix
	slots  chan struct{}
}
type viewerConn struct {
	net.Conn
	once    sync.Once
	release func()
}

func (c *viewerConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.release)
	return err
}
func (l *viewerListener) Accept() (net.Conn, error) {
	for {
		c, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		peer, err := netip.ParseAddrPort(c.RemoteAddr().String())
		if err != nil || !peer.Addr().IsPrivate() || !l.subnet.Contains(peer.Addr()) {
			c.Close()
			continue
		}
		select {
		case l.slots <- struct{}{}:
			return &viewerConn{Conn: c, release: func() { <-l.slots }}, nil
		default:
			c.Close()
		}
	}
}
