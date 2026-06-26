package tcp

import (
	"fmt"
	"net"

	"github.com/rnet-stack/go-transport/interfaces"
)

type TcpTransport struct {
	listener net.Listener
}

func NewTcpTransport(addr string) (*TcpTransport, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	fmt.Println("Listener listening to:", listener.Addr())

	return &TcpTransport{
		listener: listener,
	}, nil
}

func (t *TcpTransport) Accept() (interfaces.ReadWriteClose, net.Addr, error) {
	conn, err := t.listener.Accept()
	if err != nil {
		return nil, nil, err
	}

	tcpConn := conn.(*net.TCPConn)
	tcpConn.SetNoDelay(true)

	return NewTCPConn(tcpConn), conn.RemoteAddr(), nil
}

func (t *TcpTransport) Dial(addr string) (interfaces.ReadWriteClose, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}

	tcpConn := conn.(*net.TCPConn)
	tcpConn.SetNoDelay(true)

	return NewTCPConn(tcpConn), nil
}

func (t *TcpTransport) LocalAddr() net.Addr {
	return t.listener.Addr()
}

// var _ interfaces.Transport = (*TcpTransport)(nil)
