package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/r-ronnie-j/ngrok_server/handler"
	"github.com/r-ronnie-j/ngrok_server/utils"
)

func main() {

	error := godotenv.Load()

	if error != nil {
		log.Fatal("Failed to load the env")
	}

	fmt.Println("Hi! Welcome to ngrok proxy")
	fmt.Println()
	fmt.Println("Please enter the port you want to forward : ")

	reader := bufio.NewReader(os.Stdin)
	portText, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalln("Failed to read from the terminal")
		return
	}
	port, err := strconv.Atoi(strings.TrimSpace(portText))
	if err != nil {
		log.Fatalf("Please enter a valid number %s", err)
		return
	}

	serverPort, server, err := utils.ListenForProxyServer(
		handler.ProxyServerHandler{
			LocalPort: port,
		},
	)

	if err != nil {
		fmt.Println("Failed to listen to port for proxy server")
	}

	connectionString, err := utils.GetConnectionString(serverPort)

	if err != nil {
		fmt.Println("Failed to get the connection string from the server")
		return
	}

	fmt.Println("Success !!")
	fmt.Println("The connection string to use is :")
	fmt.Println(connectionString)
	server()
}
