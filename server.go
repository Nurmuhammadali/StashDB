package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"

	"bitcask/storage"
)

func handleConnection(conn net.Conn, store *storage.Bitcask) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		parts := strings.Fields(line)

		if len(parts) == 0 {
			continue
		}

		switch strings.ToUpper(parts[0]) {
		case "SET":
			if len(parts) < 3 {
				conn.Write([]byte("ERR usage: SET key value\n"))
				continue
			}
			key := parts[1]
			value := strings.Join(parts[2:], " ")
			if err := store.Set(key, value); err != nil {
				conn.Write([]byte("ERR " + err.Error() + "\n"))
			} else {
				conn.Write([]byte("OK\n"))
			}

		case "GET":
			if len(parts) != 2 {
				conn.Write([]byte("ERR usage: GET key\n"))
				continue
			}
			val, ok := store.Get(parts[1])
			if !ok {
				conn.Write([]byte("(nil)\n"))
			} else {
				conn.Write([]byte(val + "\n"))
			}

		case "DEL":
			if len(parts) != 2 {
				conn.Write([]byte("ERR usage: DEL key\n"))
				continue
			}
			store.Del(parts[1])
			conn.Write([]byte("OK\n"))

		default:
			conn.Write([]byte("ERR unknown command\n"))
		}
	}
}

func main() {
	store, err := storage.NewBitcask("data.log")
	if err != nil {
		panic(err)
	}
	ln, err := net.Listen("tcp", ":4000")
	if err != nil {
		panic(err)
	}
	fmt.Println("Server started on :4000")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConnection(conn, store)
	}
}
