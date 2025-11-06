package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func inverterString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	botName := "InversorBot"

	// Conectar ao servidor
	conn, err := net.Dial("tcp", "localhost:3000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Printf("Bot @%s conectado ao servidor!\n", botName)
	fmt.Println("Aguardando mensagens para inverter...\n")

	// Enviar identificação ao servidor como BOT
	fmt.Fprintf(conn, "BOT|CONNECT|%s\n", botName)

	// Ler mensagens do servidor
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()

		// Processar apenas mensagens direcionadas ao bot
		if strings.HasPrefix(msg, "FROM|") {
			parts := strings.SplitN(msg, "|", 3)
			if len(parts) == 3 {
				fromUser := parts[1]
				message := parts[2]

				fmt.Printf("Mensagem de: @%s\n", fromUser)
				fmt.Printf("Recebi: %s\n", message)

				// Inverter a mensagem
				invertida := inverterString(message)
				fmt.Printf("Resposta: %s\n\n", invertida)

				// Enviar resposta pública
				fmt.Fprintf(conn, "BOT|MSG_PUBLIC|%s\n", invertida)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Erro ao receber mensagem: %v", err)
	}
}