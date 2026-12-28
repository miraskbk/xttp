package main

import (
	"fmt"
	"net"
)

func main() {

	listener, err := net.Listen("tcp", "localhost:8080")

	if err != nil {
		fmt.Println("could not listen:", err)
		return
	}

	defer listener.Close()
	fmt.Println("waiting...")

	for {

		connection, err := listener.Accept()

		if err != nil {
			fmt.Println("could not accept:", err)
			return
		}
		fmt.Println("someone connected")

		buffer := make([]byte, 4096)

		n, err := connection.Read(buffer)
		if err != nil {
			fmt.Println("could not read: ", err)
			connection.Close()
			continue
		}

		response := "HTTP/1.1 200 OK\r\nContent-length: 5\r\n\r\nHello"

		_, err = connection.Write([]byte(response))
		if err != nil {
			fmt.Println("could not write: ", err)
		}
		fmt.Println(string(buffer[:n]))

		connection.Close()
	}
}
