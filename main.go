package main

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func handle(connection net.Conn) {
	defer connection.Close()
	buffer := make([]byte, 4096)

	for {
		connection.SetReadDeadline(time.Now().Add(5 * time.Second))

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

		if strings.Contains(parts[1], "..") {
			fmt.Println("blocked: ", parts[1])
			return
		}

		fmt.Println(parts[1])

		filename := "public" + parts[1]

		if parts[1] == "/" {
			filename = "public/index.html"
		}

		data, err := os.ReadFile(filename)

		text := string(data)
		status := "200 OK"

		if err != nil {
			fmt.Println("could not read file: ", err)
			status = "404 Not Found"
			text = "not found"
		}

		fmt.Println(status)

		response := fmt.Sprintf("HTTP/1.1 %s\r\nContent-length: %d\r\n\r\n%s", status, len(text), text)

		_, err = connection.Write([]byte(response))
		if err != nil {
			fmt.Println("could not write: ", err)
		}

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
