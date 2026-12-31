package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func handle(connection net.Conn) {
	defer connection.Close()
	reader := bufio.NewReader(connection)

	for {
		connection.SetReadDeadline(time.Now().Add(5 * time.Second))

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("could not read: ", err)
			return
		}

		parts := strings.Fields(line)

		if len(parts) < 3 {
			fmt.Println("too few arguments: ", line)
			return
		}

		if strings.Contains(parts[1], "..") {
			fmt.Println("blocked: ", parts[1])
			return
		}

		for {
			header, err := reader.ReadString('\n')
			if err != nil {
				return
			}

			if header == "\r\n" {
				break
			}

		}

		fmt.Println(parts[1])

		filename := "public" + parts[1]

		if parts[1] == "/" {
			filename = "public/index.html"
		}

		data, err := os.ReadFile(filename)

		text := string(data)
		status := "200 OK"

		contentType := "text/plain; charset=utf-8"

		switch filepath.Ext(filename) {
		case ".html":
			contentType = "text/html; charset=utf-8"
		case ".css":
			contentType = "text/css; charset=utf-8"
		case ".png":
			contentType = "image/png"
		}

		if err != nil {
			fmt.Println("could not read file: ", err)
			status = "404 Not Found"
			text = "not found"
			contentType = "text/plain; charset=utf-8"
		}

		fmt.Println(status)

		response := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-length: %d\r\n\r\n%s", status, contentType, len(text), text)

		_, err = connection.Write([]byte(response))
		if err != nil {
			fmt.Println("could not write: ", err)
			return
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
