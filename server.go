package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

type ClientInfo struct {
	conn    net.Conn
	apelido string
	isBot   bool
	ch      chan string
}

var (
	clients      = make(map[*ClientInfo]bool)
	clientsMutex sync.Mutex
	entering     = make(chan *ClientInfo)
	leaving      = make(chan *ClientInfo)
	messages     = make(chan string)
	privateMsg   = make(chan PrivateMessage)
	nickChange   = make(chan NickChangeRequest)
)

type PrivateMessage struct {
	from    string
	to      string
	message string
}

type NickChangeRequest struct {
	client  *ClientInfo
	newNick string
}

func broadcaster() {
	for {
		select {
		case msg := <-messages:
			clientsMutex.Lock()
			for cli := range clients {
				if !cli.isBot { // Bots não recebem mensagens públicas
					cli.ch <- msg
				}
			}
			clientsMutex.Unlock()

		case cli := <-entering:
			clientsMutex.Lock()
			clients[cli] = true
			clientsMutex.Unlock()

			if cli.isBot {
				log.Printf("Bot @%s acabou de entrar", cli.apelido)
				broadcastMsg := fmt.Sprintf("Bot @%s acabou de entrar", cli.apelido)
				clientsMutex.Lock()
				for c := range clients {
					if c != cli && !c.isBot {
						c.ch <- broadcastMsg
					}
				}
				clientsMutex.Unlock()
			} else {
				log.Printf("Usuário @%s acabou de entrar", cli.apelido)
				broadcastMsg := fmt.Sprintf("Usuário @%s acabou de entrar", cli.apelido)
				clientsMutex.Lock()
				for c := range clients {
					if c != cli && !c.isBot {
						c.ch <- broadcastMsg
					}
				}
				clientsMutex.Unlock()
			}

		case cli := <-leaving:
			clientsMutex.Lock()
			if clients[cli] {
				delete(clients, cli)
				close(cli.ch)
				log.Printf("Usuário @%s saiu", cli.apelido)
				broadcastMsg := fmt.Sprintf("Usuário @%s saiu", cli.apelido)
				for c := range clients {
					if !c.isBot {
						c.ch <- broadcastMsg
					}
				}
			}
			clientsMutex.Unlock()
		}
	}
}

func privateMessageHandler() {
	for pm := range privateMsg {
		log.Printf("@%s disse em privado para @%s: %s", pm.from, pm.to, pm.message)
		clientsMutex.Lock()
		for cli := range clients {
			if cli.apelido == pm.to {
				msg := fmt.Sprintf("@%s disse em privado: %s", pm.from, pm.message)
				cli.ch <- msg
				break
			}
		}
		clientsMutex.Unlock()
	}
}

func nickChangeHandler() {
	for req := range nickChange {
		clientsMutex.Lock()
		oldNick := req.client.apelido
		req.client.apelido = req.newNick
		log.Printf("Usuário @%s agora é @%s", oldNick, req.newNick)
		broadcastMsg := fmt.Sprintf("Usuário @%s agora é @%s", oldNick, req.newNick)
		for cli := range clients {
			if !cli.isBot {
				cli.ch <- broadcastMsg
			}
		}
		clientsMutex.Unlock()
	}
}

func clientWriter(conn net.Conn, ch <-chan string) {
	for msg := range ch {
		fmt.Fprintln(conn, msg)
	}
}

func findClientByNick(nick string) *ClientInfo {
	clientsMutex.Lock()
	defer clientsMutex.Unlock()
	for cli := range clients {
		if cli.apelido == nick {
			return cli
		}
	}
	return nil
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	
	// Receber tipo de cliente e apelido
	firstLine, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Erro ao ler primeira linha: %v", err)
		return
	}
	
	firstLine = strings.TrimSpace(firstLine)
	parts := strings.SplitN(firstLine, "|", 3)
	
	if len(parts) < 3 {
		log.Printf("Formato inválido: %s", firstLine)
		return
	}

	clientType := parts[0]
	// command := parts[1] // CONNECT, não precisamos usar
	apelido := parts[2]

	isBot := (clientType == "BOT")

	ch := make(chan string)
	cli := &ClientInfo{
		conn:    conn,
		apelido: apelido,
		isBot:   isBot,
		ch:      ch,
	}

	go clientWriter(conn, ch)

	entering <- cli

	// Ler mensagens do cliente
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 2 {
			continue
		}

		cmdType := parts[1]

		switch cmdType {
		case "MSG_PUBLIC":
			if len(parts) >= 3 {
				msg := parts[2]
				log.Printf("@%s disse: %s", cli.apelido, msg)
				
				// Enviar para todos usuários (não bots)
				broadcastMsg := fmt.Sprintf("@%s disse: %s", cli.apelido, msg)
				clientsMutex.Lock()
				for c := range clients {
					if !c.isBot && c != cli {
						c.ch <- broadcastMsg
					}
				}
				clientsMutex.Unlock()

				// Enviar para todos os bots (eles recebem mensagens públicas para responder)
				if !isBot {
					clientsMutex.Lock()
					for c := range clients {
						if c.isBot {
							botMsg := fmt.Sprintf("FROM|%s|%s", cli.apelido, msg)
							c.ch <- botMsg
						}
					}
					clientsMutex.Unlock()
				}
			}

		case "MSG_PRIVATE":
			if len(parts) >= 3 {
				data := parts[2]
				msgParts := strings.SplitN(data, "|", 2)
				if len(msgParts) == 2 {
					toNick := msgParts[0]
					message := msgParts[1]
					privateMsg <- PrivateMessage{
						from:    cli.apelido,
						to:      toNick,
						message: message,
					}
				}
			}

		case "CHANGENICK":
			if len(parts) >= 3 {
				newNick := parts[2]
				nickChange <- NickChangeRequest{
					client:  cli,
					newNick: newNick,
				}
			}

		case "DISCONNECT":
			leaving <- cli
			return
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Erro ao ler: %v", err)
	}

	leaving <- cli
}

func main() {
	fmt.Println("Iniciando servidor...")
	listener, err := net.Listen("tcp", "localhost:3000")
	if err != nil {
		log.Fatal(err)
	}

	go broadcaster()
	go privateMessageHandler()
	go nickChangeHandler()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go handleConn(conn)
	}
}