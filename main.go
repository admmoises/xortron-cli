package main

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Cores ANSI
const (
	RED    = "\033[0;31m"
	GREEN  = "\033[0;32m"
	YELLOW = "\033[1;33m"
	BLUE   = "\033[0;34m"
	CYAN   = "\033[0;36m"
	BOLD   = "\033[1m"
	DIM    = "\033[2m"
	NC     = "\033[0m"
)

const (
	API_URL = "https://xortron-chat.hf.space/gradio_api"
)

var sessionHash string
var historyFile string

func init() {
	home, _ := os.UserHomeDir()
	historyFile = filepath.Join(home, ".xortron_history")
}

func generateSession() {
	b := make([]byte, 8)
	rand.Read(b)
	sessionHash = hex.EncodeToString(b)
}

func printBanner() {
	fmt.Println()
	fmt.Printf("%s╔═════════════════════════════════════════════════╗%s\n", RED, NC)
	fmt.Printf("%s║      🤬 XORTRON - Criminal Computing 🤬          ║%s\n", RED, NC)
	fmt.Printf("%s║         Uncensored Chat CLI v2.0                ║%s\n", RED, NC)
	fmt.Printf("%s║                                                 ║%s\n", RED, NC)
	fmt.Printf("%s║  %sCLI by @W6rster%s                                ║%s\n", RED, CYAN, RED, NC)
	fmt.Printf("%s║  %st.me/w6rster%s                                    ║%s\n", RED, DIM, RED, NC)
	fmt.Printf("%s╚═════════════════════════════════════════════════╝%s\n", RED, NC)
	fmt.Println()
	fmt.Printf("%sSessão: %s%s\n", DIM, sessionHash, NC)
	fmt.Printf("%sComandos: /sair /novo /historico /ajuda%s\n", DIM, NC)
	fmt.Println()
}

type QueueJoinRequest struct {
	Data        []interface{} `json:"data"`
	FnIndex     int           `json:"fn_index"`
	SessionHash string        `json:"session_hash"`
}

type QueueJoinResponse struct {
	EventID string `json:"event_id"`
}

type SSEMessage struct {
	Msg    string `json:"msg"`
	Output struct {
		Data []interface{} `json:"data"`
	} `json:"output"`
}

func sendMessage(msg string) {
	// Preparar payload
	payload := QueueJoinRequest{
		Data:        []interface{}{msg, []interface{}{}},
		FnIndex:     6,
		SessionHash: sessionHash,
	}

	jsonData, _ := json.Marshal(payload)

	// Join queue
	resp, err := http.Post(API_URL+"/queue/join", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("%sErro: Falha ao conectar - %v%s\n", RED, err, NC)
		return
	}
	defer resp.Body.Close()

	var joinResp QueueJoinResponse
	json.NewDecoder(resp.Body).Decode(&joinResp)

	if joinResp.EventID == "" {
		fmt.Printf("%sErro: Falha ao obter event_id%s\n", RED, NC)
		return
	}

	// Stream response
	streamResp, err := http.Get(API_URL + "/queue/data?session_hash=" + sessionHash)
	if err != nil {
		fmt.Printf("%sErro: Falha no streaming - %v%s\n", RED, err, NC)
		return
	}
	defer streamResp.Body.Close()

	fmt.Printf("%s%sXORTRON:%s ", GREEN, BOLD, NC)

	reader := bufio.NewReader(streamResp.Body)
	var fullResponse strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			break
		}

		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		jsonStr := strings.TrimPrefix(line, "data: ")
		var sseMsg SSEMessage
		if err := json.Unmarshal([]byte(jsonStr), &sseMsg); err != nil {
			continue
		}

		switch sseMsg.Msg {
		case "estimation":
			// Fila
		case "process_generating":
			if len(sseMsg.Output.Data) > 0 {
				if arr, ok := sseMsg.Output.Data[0].([]interface{}); ok && len(arr) > 0 {
					if inner, ok := arr[0].([]interface{}); ok && len(inner) > 2 {
						if token, ok := inner[2].(string); ok {
							fmt.Print(token)
							fullResponse.WriteString(token)
						}
					}
				}
			}
		case "process_completed":
			fmt.Println()
			// Salvar histórico
			if fullResponse.Len() > 0 {
				saveHistory(msg, fullResponse.String())
			}
			return
		case "close_stream":
			return
		}
	}
}

func saveHistory(userMsg, botMsg string) {
	f, err := os.OpenFile(historyFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	timestamp := time.Now().Format("2006-01-02 15:04")
	f.WriteString(fmt.Sprintf("[%s] VOCÊ: %s\n", timestamp, userMsg))
	f.WriteString(fmt.Sprintf("[%s] XORTRON: %s\n", timestamp, botMsg))
	f.WriteString("---\n")
}

func showHistory() {
	data, err := os.ReadFile(historyFile)
	if err != nil {
		fmt.Printf("%sSem histórico%s\n", DIM, NC)
		return
	}

	lines := strings.Split(string(data), "\n")
	start := 0
	if len(lines) > 50 {
		start = len(lines) - 50
	}

	fmt.Printf("%s=== Histórico Salvo ===%s\n", CYAN, NC)
	for _, line := range lines[start:] {
		fmt.Println(line)
	}
}

func showHelp() {
	fmt.Printf("%sComandos:%s\n", CYAN, NC)
	fmt.Println("  /sair      - Sair do chat")
	fmt.Println("  /limpar    - Limpar tela")
	fmt.Println("  /novo      - Nova sessão (limpa contexto)")
	fmt.Println("  /sessao    - Ver sessão atual")
	fmt.Println("  /historico - Ver histórico salvo")
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func main() {
	generateSession()

	// Modo direto (argumento)
	if len(os.Args) > 1 {
		msg := strings.Join(os.Args[1:], " ")
		sendMessage(msg)
		return
	}

	// Modo interativo
	printBanner()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("%s%sVOCÊ:%s ", BLUE, BOLD, NC)

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		switch strings.ToLower(input) {
		case "/sair", "/exit", "/q":
			fmt.Printf("%sAté mais!%s\n", DIM, NC)
			return
		case "/limpar", "/clear", "/cls":
			clearScreen()
			printBanner()
		case "/novo", "/new", "/reset":
			generateSession()
			fmt.Printf("%sNova sessão iniciada: %s%s\n", YELLOW, sessionHash, NC)
		case "/sessao", "/session":
			fmt.Printf("%sSessão atual: %s%s\n", CYAN, sessionHash, NC)
		case "/historico", "/history", "/h":
			showHistory()
		case "/ajuda", "/help", "/?":
			showHelp()
		default:
			sendMessage(input)
		}
		fmt.Println()
	}
}
