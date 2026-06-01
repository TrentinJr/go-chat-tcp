package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Conecta ao nosso servidor de chat na porta 9000
	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		fmt.Println("Erro ao conectar ao servidor:", err)
		return
	}
	defer conn.Close()

	// Goroutine para ficar escutando o que o servidor envia (mensagens dos outros)
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}

		// CORREÇÃO 1: Tratando erro de leitura da rede
		if err := scanner.Err(); err != nil {
			fmt.Println("Erro na leitura do servidor:", err)
		}
	}()

	// Ler o que VOCÊ digita no teclado e enviar para o servidor
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		texto := scanner.Text()
		if texto == "/sair" {
			break
		}
		fmt.Fprintln(conn, texto) // Envia para a rede
	}

	// CORREÇÃO 2: Tratando erro de leitura do teclado
	if err := scanner.Err(); err != nil {
		fmt.Println("Erro na leitura do teclado:", err)
	}
}
