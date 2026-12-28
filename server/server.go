package server

import (
	"errors"
	"io"
	"log"
	"net"
	"os"
)

var logger = log.New(os.Stdout, "[Log] ", log.Ltime|log.Lmicroseconds)

func ListenAndServe(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()

	logger.Printf("Connection Address : %v", conn.RemoteAddr())
	buf := make([]byte, 2048)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			logger.Printf("%v %q", conn.RemoteAddr(), buf[:n])
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				logger.Printf("read error: %v", err)
			}
			return
		}
	}
}
