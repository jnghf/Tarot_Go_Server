package server

import (
	"encoding/json"
	"log"
	"time"

	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
)

/*
Traitement messages de type Cartes
*/
func traiterCards(client *common.Client, cartes CardsPayload) {
	////#log.Printf("TraiterMessage - Action type: %s %v\n", action.ActionType, client) ////
	switch cartes.CardsType {
	case "finEcartDog":
		//#log.Println("FINECARTDOG ", cartes.Pos, "  ", cartes.Cards)
		msg := buildJsonMsg("action", "razChien", "", " ")
		client.Groupe.Messages <- msg
		//#log.Println("CHIEN11 : ", client.Groupe.Chien)
		client.Groupe.Chien = CardsFromClient(client, cartes.Cards)
		//#log.Println("CHIEN2 : ", client.Groupe.Chien)
		//#log.Println("MAJ DOG")

	case "finEcartHand":
		//#log.Println("FINECARTHAND ", cartes.Pos, "  ", cartes.Cards)

		client.Hand = CardsFromClient(client, cartes.Cards)

		//carte.AffChien(client) ////
		//carte.AffHands(client) ////
		//#log.Println("CHIEN3 : ", client.Hand)
		//if client.Auto {  ///M
		carte.MajMemosPreneur(client)
		//carte.AffMemos(client) ///
		//}  ///M
		//#log.Println("MAJ HAND")
	default:
		//#log.Println("TRAITERCARTE - INCONNU")
	}
}

/*
Traitement messages de type Int3
*/
func traiterInt3(client *common.Client, carte Int3Payload) {
	////#log.Printf("TraiterMessage - Action type: %s %v\n", action.ActionType, client) ////
	switch carte.CardType {
	case "carteJeu":
		//#log.Println("CARTEJEU ", carte.Pos, carte.Genre, carte.Value) ////
		client.RxCarte = true
		cteJeu = carte

	default:
		//#log.Println("TRAITERCARTE - INCONNU")
	}
}

/*
Traitement messages de type Action
*/
func traiterAction(client *common.Client, action ActionPayload) {
	//log.Printf("TraiterMessage - Action type: %s %v\n", action.ActionType, client)
	switch action.ActionType {
	case "cnx": //// ???????
		//#log.Println("CONNEXION ", string(action.Arg1), string(action.Arg2)) ////
		// Maj Nom si doublon precedemment
		//playerName := string(action.Arg1)
		//client.Nom = playerName
		// client.Pos =  ////////////

		ajout, _ := ajouterClientAuGroupe(client)

		////???
		if ajout {
			//#log.Println("CONNEXIONIF ", string(action.Arg1)) ////
			//#log.Println("AUTOMANU", string(action.Arg2))
			client.Nom = string(action.Arg1)
			/*?
			/////  envoi msg -> groupe ?
			var msg common.Message
			for c := range client.Groupe.Joueurs {
				msg = buildJsonMsg("cnx", "carteDonneur", c.Pos, c.Nom)
				//#log.Println("TRAITERACTION SEND GROUP: ", msg)
				client.Groupe.Messages <- msg
			} */
		}
		/////???
	case "message": // pour essai - 	appui sur Quitter
		//#log.Printf("CLIENT: %s - MESSAGE: %s\n", client.Nom, action.Arg1) ////
		msg := buildJsonMsg("cdeGroupe", "test1", "qtest", " ")
		//#log.Println("TRAITERACTION MESSAGE SENDGROUPE: ", msg) ////
		client.Groupe.Messages <- msg
	case "choixEnchere":
		log.Println("CHOIXENCHERE ", action.Arg1)
		choix := action.Arg1
		time.Sleep(1 * time.Second) ///
		if choix != "Passe" {
			client.Groupe.NomPreneur = client.Nom
			client.Groupe.Enchere = choix
		}
		msg := buildJsonMsg("action", "ackEnchere", choix, client.Nom)
		log.Println("TRAITERACTION SEND GROUP: ", msg)
		client.Groupe.Messages <- msg

		client.OkEnch = true
	default:
		log.Println("TRAITERACTION ACTION - INCONNU", action.ActionType)
	}
}

/*
Fonction pour traiter les messages reçus d'un client
*/
func traiterMessage(client *common.Client, message common.Message) {
	//log.Printf("TraiterMessage: %s %v\n", message.Type, client)
	switch message.Type {
	case "action":
		var action ActionPayload
		log.Println("TRT ACTION") ////
		if err := json.Unmarshal(message.Payload, &action); err != nil {
			log.Println("Erreur de parsing du payload action :", err)
			return
		}
		traiterAction(client, action)
	case "cartes":
		var cartes CardsPayload
		//#log.Println("TRT CARTES") ////
		if err := json.Unmarshal(message.Payload, &cartes); err != nil {
			//#log.Println("Erreur de parsing du payload action :", err)
			return
		}
		traiterCards(client, cartes)
	case "int3":
		var carte Int3Payload
		//#log.Println("TRT INT3") ////
		if err := json.Unmarshal(message.Payload, &carte); err != nil {
			//#log.Println("Erreur de parsing du payload carte :", err)
			return
		}
		traiterInt3(client, carte)
		/*? 	case "data":
		var data DataPayload
		if err := json.Unmarshal(message.Payload, &data); err != nil {
			//#log.Println("Erreur de parsing du payload data :", err)
			return
		}
		//#log.Printf("Données reçues de %s : %s = %s", client.Nom, data.Key, data.Value) ////
		client.Groupe.Messages <- message */
	default:
		//#log.Println("Type de message inconnu :", message.Type)
	}
}
