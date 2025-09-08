package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"math/rand"

	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

const PORT = ":9000"

var (
	groupes          = make(map[int]*common.Groupe)
	prochainIDGroupe = 1
	mutex            sync.Mutex
	upgrader         = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

/*
Gestionnaire pour les connexions WebSocket
*/
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	var message common.Message
	var auto bool

	//#log.Println("HandleWebSocket")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		//#log.Println("Erreur lors de l'upgrade :", err)
		return
	}
	defer conn.Close()

	err = conn.ReadJSON(&message)
	if err != nil {
		//#log.Println("Erreur réception du nom :", err)
		return
	}
	//#log.Println("HANDLE: ", message.Type, string(message.Payload))
	if message.Type == "action" {
		var action ActionPayload
		if err := json.Unmarshal(message.Payload, &action); err != nil {
			//#log.Println("Erreur de parsing du payload action :", err)
			return
		}
		if action.ActionType == "cnx" {
			playerName := string(action.Arg1)
			if action.Arg2 == "Computer" {
				auto = true
				playerName += " (IA)"
			} else {
				auto = false
			}
			//#log.Println("CNXAUTO: ", playerName, auto) ///
			client := &common.Client{
				Conn:   conn,
				Nom:    playerName, // Remplacez par le nom réel du joueur
				Groupe: nil,
				Pos:    0,
				Auto:   auto,
			}
			//#log.Println("AUTOMANU", client.Auto) ///
			ajout, quatre := ajouterClientAuGroupe(client)
			if ajout {
				var msg common.Message
				for cl, _ := range client.Groupe.Joueurs {
					////#log.Println("FORC2 ", c.Pos, c.Nom)
					msg = buildJsonMsg("cnx", "cnxOk", cl.Pos, cl.Nom)
					client.Groupe.Messages <- msg
				}
				if quatre {
					var wg sync.WaitGroup ////+

					//#log.Printf("4 joueurs groupe %d- La partie peut commencer\n", client.Groupe.ID)
					//// debut partie
					client.Groupe.Paq = carte.Init_paquet()
					msg = buildJsonMsg("action", "4Joueurs", "", " ") ////
					//#log.Println("HANDLESOCKET SEND 4 JOUEURS: ", msg)
					client.Groupe.Messages <- msg
					// Tirage au sort du premier Donneur
					client.Groupe.Donneur = rand.Intn(4)
					client.Groupe.Paq = carte.Init_paquet()

					wg.Add(1)                ////+
					go jeuCarte(client, &wg) //// 2: donneur

					//jeuCarte(client)
				}
			}

			for {
				var message common.Message
				err := conn.ReadJSON(&message)
				if err != nil {
					if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
						log.Printf("Erreur inattendue de fermeture : %v", err)
					}
					break
				}
				traiterMessage(client, message)
			}
		}
	}
}

/*
Fonction Principale pour le Lancement du Serveur
*/
func MainServer() {
	http.HandleFunc("/ws", HandleWebSocket)
	//#log.Println("Serveur démarré sur le port 8080")
	err := http.ListenAndServe(PORT, nil)
	if err != nil {
		log.Fatal("Erreur lors du démarrage du serveur :", err)
	}
}
