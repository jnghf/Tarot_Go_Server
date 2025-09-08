package main

import (
	"Tarot_Go_Server/server"
	"log"
	"net/http"
	_ "net/http/pprof"
)

// func initLogger() {
// 	// Ouvre (ou crée) le fichier
// 	f, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
// 	if err != nil {
// 		panic(err)
// 	}
// 	//defer f.Close()

// 	// Crée un handler JSON ou texte vers ce fichier
// 	handler := slog.TarotextHandler(f, &slog.HandlerOptions{
// 		Level:       slog.LevelDebug, // niveau minimal de log
// 		ReplaceAttr: nil,             // pas de customisation
// 	})
// 	logger := slog.New(handler)
// 	// Définit ce logger comme logger global
// 	slog.SetDefault(logger)

// 	logger.Info("AAAAAA")

// }

func initPprof() {
	go func() {
		log.Println("pprof accessible sur http://localhost:6060/debug/pprof/")
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()
}

func main() {
	//var logger *slog.Logger

	//#log.Println("Lancement du Serveur")
	//initLogger()

	//initPprof()

	server.CreateFilePartie()

	server.MainServer()

}
