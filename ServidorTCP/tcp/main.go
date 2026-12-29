package main

import (
	"bufio"
	"fmt"
	"log"
	"net" // Package net provides a portable interface for network I/O, including TCP/IP, UDP, domain name resolution, and Unix domain sockets.
)

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:9000") // Listen reserva el puerto.
	if err != nil {
		log.Fatal(err)
	}

	defer ln.Close()
	log.Println("TCP escuchando en", ln.Addr())

	for {
		conn, err := ln.Accept() // espera un cliente
		// Accept entrega una conexión con el handshake ya hecho: de eso se encarga el kernel, no tu código.
		if err != nil {
			log.Println("accept:", err)
			continue
		}
		go atender(conn) // una goroutine por cliente
		// permite atender varios clientes a la vez.
	}
}

func atender(conn net.Conn) {
	defer conn.Close()
	log.Println("conectado:", conn.RemoteAddr())

	sc := bufio.NewScanner(conn)
	for sc.Scan() { // lee línea por línea
		log.Printf("%s dice: %q", conn.RemoteAddr(), sc.Text())
		fmt.Fprintf(conn, "eco: %s\n", sc.Text())
	}
	if err := sc.Err(); err != nil {
		log.Println("lectura:", err)
	}
	log.Println("desconectado:", conn.RemoteAddr())
}
