package tcp

import (
	"encoding/binary"
	"errors"
	"net"

	"github.com/rnet-stack/go-transport/interfaces"
)

type TcpConn struct {
	conn net.Conn
}

func NewTCPConn(conn net.Conn) *TcpConn {
	return &TcpConn{
		conn: conn,
	}
}

func (c *TcpConn) Read(buf []byte) (int, error) {
	return c.conn.Read(buf)
}

func (c *TcpConn) ReadExact(buf []byte) error {
	total := 0
	for total < len(buf) {
		n, err := c.conn.Read(buf[total:])
		if err != nil {
			return err
		}

		total += n
	}

	return nil
}

func (c *TcpConn) RecvMsg() ([]byte, error) {
	lenBuf := make([]byte, 4)

	if err := c.ReadExact(lenBuf); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(lenBuf)
	data := make([]byte, length)

	if err := c.ReadExact(data); err != nil {
		return nil, err
	}

	return data, nil
}

func (c *TcpConn) SendBytes(msg []byte) error {
	buf := make([]byte, 4+len(msg))

	binary.BigEndian.PutUint32(buf[:4], uint32(len(msg)))
	copy(buf[4:], msg)

	return c.Write(buf)
}

func (c *TcpConn) Write(buf []byte) error {
	total := 0

	for total < len(buf) {
		n, err := c.conn.Write(buf[total:])
		if err != nil {
			return nil
		}

		if n == 0 {
			return errors.New("connection closed")
		}

		total += n
	}

	return nil
}

func (c *TcpConn) Close() error {
	return c.conn.Close()
}

func (c *TcpConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *TcpConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

var _ interfaces.ReadWriteClose = (*TcpConn)(nil)
