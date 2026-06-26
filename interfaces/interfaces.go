package interfaces

import "net"

type Transport interface {
	Accept() (ReadWriteClose, net.Addr, error)
	Dial(add net.Addr) (ReadWriteClose, error)
}

type ReadWriteClose interface {
	Read(buf []byte) (int, error)
	ReadExact(buf []byte) error
	RecvMsg() ([]byte, error)

	SendBytes(msg []byte) error
	Write(buf []byte) error
	Close() error

	LocalAddr() net.Addr
	RemoteAddr() net.Addr
}
