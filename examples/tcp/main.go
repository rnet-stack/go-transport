package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/rnet-stack/go-transport/interfaces"
	"github.com/rnet-stack/go-transport/tcp"
)

func pingHandlerServer(conn interfaces.ReadWriteClose) error {
	fmt.Println("NEW CONNECTION")

	payload, err := conn.RecvMsg()
	if err != nil {
		return err
	}

	fmt.Println("Received:", string(payload))
	if err := conn.SendBytes(payload); err != nil {
		return err
	}

	return nil
}

func pingHandlerDialer(conn interfaces.ReadWriteClose) error {
	fmt.Println("NEW CONNECTION")

	payload := []byte("onsdoigjosijg")
	if err := conn.SendBytes(payload); err != nil {
		return err
	}

	payload, err := conn.RecvMsg()
	if err != nil {
		return err
	}

	fmt.Println("Received:", string(payload))
	return nil
}

func main() {
	var mode string
	if len(os.Args) >= 3 && os.Args[1] == "--mode" {
		mode = strings.ToUpper(os.Args[2])
	}

	fmt.Println("Running as -", mode)

	transport, err := tcp.NewTcpTransport("127.0.0.1:0")
	if err != nil {
		return
	}

	if mode == "SERVER" {
		fmt.Println("Run: \ngo run -race . --mode DIALER --addr", transport.LocalAddr())

		for {
			conn, _, err := transport.Accept()
			if err != nil {
				return
			}

			go pingHandlerServer(conn)
		}
	} else {
		remoteAddr := string(os.Args[4])
		fmt.Println("Dialing:", remoteAddr)

		conn, err := transport.Dial(remoteAddr)
		if err != nil {
			return
		}

		go pingHandlerDialer(conn)
	}

}
