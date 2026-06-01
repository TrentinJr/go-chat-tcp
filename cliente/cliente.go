package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {

	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		fmt.Println("Erro ao conectar ao servidor:", err)
		return
	}
	defer conn.Close()

	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Erro na leitura do servidor:", err)
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		texto := scanner.Text()
		if texto == "/sair" {
			break
		}
		fmt.Fprintln(conn, texto)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Erro na leitura do teclado:", err)
	}
}
