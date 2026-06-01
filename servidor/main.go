package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type Cliente struct {
	conexao net.Conn
	nome    string
}

var (
	mensagens = make(chan string)

	clientes = make(map[net.Conn]Cliente)
)

func main() {

	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("Erro ao iniciar o servidor:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Servidor de Chat TCP rodando na porta :9000...")

	go gerenciadorDeMensagens()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Erro ao aceitar conexão:", err)
			continue
		}

		go lidarComCliente(conn)
	}
}

func lidarComCliente(conn net.Conn) {
	defer conn.Close()

	// MODIFICADO: Adicionamos o \n no final de "Digite seu nome:" para forçar o envio imediato
	conn.Write([]byte("Bem-vindo ao GoChat TCP!\nDigite seu nome:\n"))

	// 1. LER O NOME (Sem usar o .Scan() do loop)
	leitor := bufio.NewReader(conn)
	nomeBytes, err := leitor.ReadString('\n')
	if err != nil {
		return
	}

	nome := strings.TrimSpace(nomeBytes)

	novoCliente := Cliente{conexao: conn, nome: nome}
	clientes[conn] = novoCliente

	mensagens <- fmt.Sprintf("📢 [%s] entrou no chat!\n", nome)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		texto := scanner.Text()
		if texto == "/sair" {
			break
		}

		mensagens <- fmt.Sprintf("[%s]: %s\n", nome, texto)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Erro de leitura no cliente %s: %v\n", nome, err)
	}

	delete(clientes, conn)
	mensagens <- fmt.Sprintf("❌ [%s] saiu do chat.\n", nome)
}
func gerenciadorDeMensagens() {
	for {

		msg := <-mensagens

		for conn := range clientes {
			_, err := conn.Write([]byte(msg))
			if err != nil {
				conn.Close()
				delete(clientes, conn)
			}
		}
	}
}
