package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9000") // aquí ocurre el handshake
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	fmt.Println("Conectado. Escribe algo y presiona Enter:")

	teclado := bufio.NewScanner(os.Stdin)
	servidor := bufio.NewScanner(conn)

	for teclado.Scan() {
		fmt.Fprintln(conn, teclado.Text()) // envía la línea
		if !servidor.Scan() {              // espera la respuesta
			break
		}
		fmt.Println(servidor.Text())
	}

	if err := teclado.Err(); err != nil {
		log.Println("error leyendo el teclado:", err)
	}
	if err := servidor.Err(); err != nil {
		log.Println("error de red:", err)
	}
	fmt.Println("Conexión terminada")
}
