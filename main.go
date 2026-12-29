package main

import (
	"fmt"
	"net"
	"strings"
)

func handle(connection net.Conn) {
	defer connection.Close()
	buffer := make([]byte, 4096)

	n, err := connection.Read(buffer)
	if err != nil {
		fmt.Println("could not read: ", err)
		return
	}

	request := string(buffer[:n])
	parts := strings.Fields(request)

	if len(parts) < 3 {
		fmt.Println("too few arguments: ", request)
		return
	}

	fmt.Println(parts[1])

	text := "hello"
	status := "200 OK"

	switch parts[1] {
	case "/":
		status = "200 OK"
		text = "hello"
	case "/cats":
		status = "200 OK"
		text = "meow"

	default:
		status = "404 Not Found"
		text = "not found"
	}

	fmt.Println(status)
	fmt.Println(text)

	response := fmt.Sprintf("HTTP/1.1 %s\r\nContent-length: %d\r\n\r\n%s", status, len(text), text)

	_, err = connection.Write([]byte(response))
	if err != nil {
		fmt.Println("could not write: ", err)
	}

}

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
		go handle(connection)

	}
}
