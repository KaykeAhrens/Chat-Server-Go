package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	// Solicitar nickname
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Digite seu apelido: ")
	apelido, _ := reader.ReadString('\n')
	apelido = strings.TrimSpace(apelido)

	if apelido == "" {
		fmt.Println("Apelido não pode ser vazio!")
		return
	}

	// Conectar ao servidor
	conn, err := net.Dial("tcp", "localhost:3000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Printf("Conectado ao servidor como @%s\n", apelido)
	fmt.Println("Comandos disponíveis:")
	fmt.Println("  \\msg [mensagem] - Enviar mensagem pública")
	fmt.Println("  \\msg @[usuario] [mensagem] - Enviar mensagem privada")
	fmt.Println("  \\changenick [novo_apelido] - Trocar apelido")
	fmt.Println("  \\exit - Sair do chat")
	fmt.Println()

	// Enviar identificação ao servidor
	fmt.Fprintf(conn, "USER|CONNECT|%s\n", apelido)

	done := make(chan struct{})

	// Goroutine para receber mensagens do servidor
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			msg := scanner.Text()
			
			// Filtrar mensagens do protocolo interno
			if strings.HasPrefix(msg, "FROM|") {
				continue
			}
			
			fmt.Println(msg)
		}
		if err := scanner.Err(); err != nil {
			log.Printf("Erro ao receber mensagem: %v", err)
		}
		done <- struct{}{}
	}()

	// Goroutine para enviar mensagens
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			input := strings.TrimSpace(scanner.Text())

			if input == "" {
				continue
			}

			// Processar comandos
			if strings.HasPrefix(input, "\\") {
				parts := strings.Fields(input)
				if len(parts) == 0 {
					continue
				}

				command := parts[0]

				switch command {
				case "\\exit":
					fmt.Fprintf(conn, "USER|DISCONNECT|\n")
					fmt.Println("Saindo do chat...")
					conn.Close()
					return

				case "\\changenick":
					if len(parts) < 2 {
						fmt.Println("Uso: \\changenick [novo_apelido]")
						continue
					}
					newNick := parts[1]
					fmt.Fprintf(conn, "USER|CHANGENICK|%s\n", newNick)
					apelido = newNick
					fmt.Printf("Apelido alterado para @%s\n", newNick)

				case "\\msg":
					if len(parts) < 2 {
						fmt.Println("Uso: \\msg [mensagem] ou \\msg @[usuario] [mensagem]")
						continue
					}

					// Verificar se é mensagem privada
					if strings.HasPrefix(parts[1], "@") {
						// Mensagem privada
						if len(parts) < 3 {
							fmt.Println("Uso: \\msg @[usuario] [mensagem]")
							continue
						}
						toUser := strings.TrimPrefix(parts[1], "@")
						message := strings.Join(parts[2:], " ")
						fmt.Fprintf(conn, "USER|MSG_PRIVATE|%s|%s\n", toUser, message)
					} else {
						// Mensagem pública
						message := strings.Join(parts[1:], " ")
						fmt.Fprintf(conn, "USER|MSG_PUBLIC|%s\n", message)
					}

				default:
					fmt.Println("Comando desconhecido. Use \\msg, \\changenick ou \\exit")
				}
			} else {
				// Se não começar com \, tratar como mensagem pública
				fmt.Fprintf(conn, "USER|MSG_PUBLIC|%s\n", input)
			}
		}

		if err := scanner.Err(); err != nil {
			log.Printf("Erro ao ler entrada: %v", err)
		}
	}()

	<-done
}