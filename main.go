package main

import (
	"Tarot_Go_Server/server"
	_ "net/http/pprof"
)

func main() {

	server.CreateFilePartie()

	server.MainServer()

}
