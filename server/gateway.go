package server

import (

	//"Tarot_Go_Server/carte"
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"fmt"
	"runtime"
)

const (
	COEUR = iota
	PIQUE
	CARREAU
	TREFLE
	ATOUT
	EXCUSE
)

/*
Envoi Chien à un Joueur
*/
func SendDogClient(cl *common.Client) {
	pp := CardsToClient(cl.Groupe.Chien)
	msg := buildJsonMsg("cartes", "sendDog", cl.Pos, pp)
	// //#log.Println("SEND CHIEN ", msg)  ////
	//carte.AffChien(cl) ////D
	err := SafeWriteJSON(cl, msg)
	if err != nil {
		//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", cl.Nom, err)
	}
}

/*
Envoi Chien aux 4 Joueurs
*/
func SendDog(client *common.Client) {
	for cl, _ := range client.Groupe.Joueurs {
		SendDogClient(cl)
	}

}

/*
Envoi Main à 1 Joueur
*/
func SendHandClient(cl *common.Client) {
	// Conversion format des mains:  Carte --> Client
	pp := CardsToClient(cl.Hand)
	msg := buildJsonMsg("cartes", "sendHand", cl.Pos, pp)
	err := SafeWriteJSON(cl, msg)
	if err != nil {
		//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", cl.Nom, err)
	}
}

/*
Distribution puis mise en forme pour envoi au Client
*/
func Distribution(client *common.Client, j int) {
	//#log.Println("DISTRIBUTION")
	carte.AffPaquet(client.Groupe.Paq)
	carte.Distribuer(client, client.Groupe.Paq, j)
	carte.AffHands(client)

	// Envoi aux 4 Joueurs
	for cl, _ := range client.Groupe.Joueurs {
		SendHandClient(cl)
	}
}

/*
Récupération genre et val carte pour envoi au Client
*/
func CardToClient(cte common.Carte) (genre, val int) {
	if cte.Exc {
		return EXCUSE, 0
	} else if cte.Atout {
		return ATOUT, cte.Ind - 1 // paquet 1..21
	} else {
		return cte.Color, cte.Ind - 1 // paquet 1..15
	}
}

/*
Conversion format carte :  Carte --> Client
*/
func CardsToClient(p []common.Carte) (e []Card) {
	var ic Card
	for _, c := range p {
		ic.Genre, ic.Value = CardToClient(c)
		e = append(e, ic)
	}
	return e
}

/*
Conversion carte format client ==> format Carte pour Server
*/
// func CardFromClient(client *common.Client, c Int3Payload) common.Carte {
// 	var ic common.Carte
// 	switch c.Genre {
// 	case carte.EXCUSE:
// 		ic.Exc = true
// 	case carte.ATOUT:
// 		ic.Atout = true
// 		ic.Ind = c.Value + 1
// 	default:
// 		ic.Atout = false
// 		ic.Color = c.Genre
// 		ic.Ind = c.Value + 1
// 	}
// 	// Récupération de la valeur (points) d'une carte
// 	fc, err := carte.Find_carte_in_paquet(client.Groupe.Paq, ic.Exc, ic.Atout, ic.Color, ic.Ind)
// 	if err != nil {
// 		//#log.Println("Carte non trouvée")
// 	}
// 	ic.Val = fc.Val
// 	return ic
// }

/*
Conversion carte format client []==> format Carte [] pour Server
//
*/
func CardsFromClient(client *common.Client, cards []Card) (cte []common.Carte) {
	var ic common.Carte
	for _, c := range cards {
		switch c.Genre {
		case carte.EXCUSE:
			ic.Exc = true
		case carte.ATOUT:
			ic.Atout = true
			ic.Ind = c.Value + 1
		default:
			ic.Atout = false
			ic.Color = c.Genre
			ic.Ind = c.Value + 1
		}
		// Récupération de la valeur (points) d'une carte
		fc, err := carte.Find_carte_in_paquet(client.Groupe.Paq, ic.Exc, ic.Atout, ic.Color, ic.Ind)
		if err != nil {
			//#log.Println("Carte non trouvée")
		}
		ic.Val = fc.Val

		cte = append(cte, ic)
	}
	return cte
}

/*
Recherche d'une carte au format Client dans Hand Joueur
return Carte
*/
func findCarteJeu(client *common.Client, cteJeu Int3Payload, jr int) common.Carte {
	var cte common.Carte
	cl := common.FindClient(client, jr)

	for _, cte = range cl.Hand {
		if cteJeu.Genre == carte.EXCUSE && cte.Exc {
			return cte
		} else if cteJeu.Genre == carte.ATOUT && cte.Atout && cteJeu.Value+1 == cte.Ind {
			return cte
		} else if cteJeu.Genre == cte.Color && !cte.Atout && cteJeu.Value+1 == cte.Ind {
			return cte
		}
	}
	return cte
}

func SurvAlloc() {
	var mem runtime.MemStats

	runtime.ReadMemStats(&mem)
	fmt.Printf("Alloc = %v KB\n", mem.Alloc/1024)
	fmt.Printf("TotalAlloc = %v KB\n", mem.TotalAlloc/1024)
	fmt.Printf("Sys = %v KB\n", mem.Sys/1024)
	fmt.Printf("NumGC = %v\n", mem.NumGC)

	fmt.Println("goroutines", runtime.NumGoroutine())
}
