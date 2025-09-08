package server

import (
	"encoding/json"

	"Tarot_Go_Server/common"
)

/*
Recherche de doublon de noms dans un groupe
*/
func nameInGroupe(groupe *common.Groupe, client *common.Client) bool {
	for cl, _ := range groupe.Joueurs {
		//#log.Println("ClNOM: ", cl.Nom)
		if cl.Nom == client.Nom {
			msg := buildJsonMsg("action", "nameInGroupe", client.Nom, " ")
			//#log.Println("NAMEINGROUPE ", msg)
			err := SafeWriteJSON(cl, msg)
			if err != nil {
				//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", client.Nom, err)
			}
			return true
		}
	}

	return false
}

/*
Ajouter un Client à un groupe
*/
func ajouterClientAuGroupe(client *common.Client) (ajout, quatre bool) {
	//var wg sync.WaitGroup  //?
	mutex.Lock()
	defer mutex.Unlock()

	// Trouver un groupe avec moins de 4 joueurs
	for _, groupe := range groupes {
		if len(groupe.Joueurs) < 4 {
			// Doublon dans groupe
			if nameInGroupe(groupe, client) {
				//#log.Println("Deja connu")
				return false, false
			}

			groupe.Joueurs[client] = true
			client.Groupe = groupe
			client.Pos = len(groupe.Joueurs) - 1
			//#log.Printf("Ajouter Client %s au groupe %d\n", client.Nom, client.Groupe.ID)
			if len(groupe.Joueurs) == 4 {
				return true, true
			}

			return true, false
		}
	}

	// Si aucun groupe disponible, créer un nouveau groupe
	nouveauGroupe := &common.Groupe{
		ID:       prochainIDGroupe,
		Joueurs:  make(map[*common.Client]bool),
		Messages: make(chan common.Message),
	}
	//#log.Printf("Ajouter client %s au groupe %d\n", client.Nom, nouveauGroupe.ID)
	prochainIDGroupe++
	nouveauGroupe.Joueurs[client] = true
	client.Groupe = nouveauGroupe

	groupes[nouveauGroupe.ID] = nouveauGroupe

	// Démarrer la gestion des messages pour le nouveau groupe
	//wg.Add(1)  ///?
	go gererMessagesGroupe(nouveauGroupe) //?  , &wg)

	//wg.Wait()  ///?
	return true, false
}

/*
Gestion des messages au sein d'un groupe
*/
func gererMessagesGroupe(groupe *common.Groupe) { //?  , wg *sync.WaitGroup) {
	////#log.Println("GMG")
	//defer wg.Done() ///?

	for msg := range groupe.Messages {
		//message := <-groupe.Messages
		////#log.Println("GERERMSGGROUPE: ", msg.Type, string(msg.Payload))

		switch msg.Type {
		case "cdeGroupe":
			var cdg ActionPayload
			if err := json.Unmarshal(msg.Payload, &cdg); err != nil {
				//#log.Println("Erreur de parsing du payload action :", err)
				return
			}
			switch cdg.ActionType {
			case "test1":
				//#log.Println("TST1") ////
			default:
				//#log.Println("TST-DEFAULT") ////
			}
		case "carte":
			//#log.Println("CARTE OKKK ", groupe.ID, " ", len(groupe.Joueurs))
			for cl := range groupe.Joueurs {
				////#log.Println("GclientCarte")
				err := SafeWriteJSON(cl, msg)
				if err != nil {
					//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", cl.Nom, err)
					cl.Conn.Close()
					delete(groupe.Joueurs, cl)
				}
			}
		default:
			//#log.Println("GERER-DEFAULT: ", groupe.ID, msg.Type, string(msg.Payload)) ////

			for cl := range groupe.Joueurs {
				err := SafeWriteJSON(cl, msg)
				if err != nil {
					//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", cl.Nom, err)
					cl.Conn.Close()
					delete(groupe.Joueurs, cl)
				}

			}
		}
	}
}
