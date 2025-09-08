package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"slices"
	"time"

	"log"
	"math/rand"
	"sync"
)

var cteJeu Int3Payload

func InitPartie(client *common.Client) {
	for cl, _ := range client.Groupe.Joueurs {
		cl.Chasse = false
	}
	// .......................
}

/*
Procédure principale du Jeu
- Mélanger/Couper paquet de cartes
- Boucle "Parties"
--- Distribution
--- Analyse jeu Joueurs
--- Encheres / break boucle "Parties" si "Passe"
--- Ecart si "Garde"
--- Boucle 18 plis
----- Boucle Pli
------- Choix Joueur
------- Analyse si carte acceptée
------- Affichage
------- Memo
----- Gagnant Pli ?
---- Calcul des scores
---- Reconstitution paquet / Couper
- Fin
*/
func jeuCarte(client *common.Client, wg *sync.WaitGroup) {
	// var wg sync.WaitGroup
	var petitAuBout bool
	var cteEnt common.Carte
	var atoutMax int

	//var numPartie = 0

	var msg common.Message

	//defer wg.Done() ////+

	client.Groupe.NumPartie = 0
	client.Groupe.Donneur = rand.Intn(4)
	client.Groupe.Paq = carte.Melanger_paquet(client.Groupe.Paq) ///
	client.Groupe.Paq = carte.Couper_paquet(client.Groupe.Paq)   ///

	for {
		petitAuBout = false
		//#log.Println("DONNEUR before: ", client.Groupe.Donneur)
		msg = buildJsonMsg("action", "nameDonneur", findName(client, client.Groupe.Donneur), " ")
		client.Groupe.Messages <- msg

		entame := carte.Next_joueur(client.Groupe.Donneur)
		Distribution(client, entame)

		carte.MajMemo(client)
		//carte.AffMemos(client) ///M

		carte.RazPlis(client)

		creaEncheres(client) /////P

		//#log.Println("APRES CREA ENCHERES : ", client.Groupe.NomPreneur, client.Groupe.Preneur, client.Groupe.Enchere)
		if client.Groupe.Enchere != "Passe" {
			client.Groupe.Preneur = common.FindPreneurByName(client, client.Groupe.NomPreneur)
			//#log.Println("AVANTECART")
			//carte.AffChien(client) ////M
			//#log.Println("CHIEN1 : ", client.Groupe.Chien) ////D
			//carte.AffHands(client) ////M

			AffMainsChienPartie(client, false) // pour Debug Avant Ecart

			EcartGarde(client)

			AffMainsChienPartie(client, true) // pour Debug Après Ecart

			//#log.Println("APRESECART")
			InitPartie(client)

			for pl := 0; pl < common.MAXPLIS; pl++ {

				i := 0
				jr := entame
				client.Groupe.JoueurExc = -1 // Flag pour écart EXC du pli gagnant
				atoutMax = 0

				for i < 4 {
					cl := common.FindClient(client, jr)
					if !cl.Auto {
						JeuManu(client, &cteEnt, pl, entame, &i, &jr, &atoutMax, &petitAuBout)
					} else {
						//JeuManu(cl, &cteEnt, pl, &entame, &i, &jr, &atoutMax, &petitAuBout)
						JeuIA(client, &cteEnt, pl, entame, &i, &jr, &i, &atoutMax, &petitAuBout)
					}
					time.Sleep(100 * time.Millisecond) //400
				}
				log.Println("ENT1: ", entame)
				EnregPliPartie(client, client.Groupe.Pli, pl, entame) /// pour debuggage

				// gagnant pli
				entame = EnrGagnantPli(client, entame, client.Groupe.JoueurExc)
				log.Println("GAGNANT ", entame)
				EnregGagnantPli(pl, entame) // pour debug
			}
			//#log.Println("PRENEUR: ", client.Groupe.Preneur) ////
			//carte.AffChien(client) ////
			//carte.AffHands(client) ////
			//  Calcul des scores
			////client.Groupe.Preneur = common.FindPreneurByName(client, client.Groupe.NomPreneur)  //////
			//#log.Println("Preneur ", client.Groupe.NomPreneur, client.Groupe.Preneur)
			carte.Marque(client, common.GARDE, client.Groupe.Preneur, client.Groupe.NumPartie, petitAuBout)
			sendScores(client)
			//log.Println("PARTIE N°: ", client.Groupe.NumPartie)

			AffPartie(client.Groupe.NumPartie, client.Groupe.Preneur, client.Groupe.Enchere, client.Score) /// pour debug

		}

		client.Groupe.NumPartie++

		carte.Reconst_Plis_Chien(client, &client.Groupe.Paq) ////P  tester avec 18 plis - OK
		if len(client.Groupe.Paq) != 78 {
			log.Fatal("ANOMALIE RECONSTRUCTION PAQUET")
		}
		carte.Couper_paquet(client.Groupe.Paq)

		client.Groupe.Donneur = carte.Next_joueur(client.Groupe.Donneur)

		SurvAlloc()

	}
}

/*
 */
func JeuManu(client *common.Client, cteEnt *common.Carte, pl, entame int, i, jr, atoutMax *int, petitAuBout *bool) {
	var wg sync.WaitGroup
	var cte common.Carte

	cl := askClient(client, *jr)
	cl.RxCarte = false
	wg.Add(1)

	for {
		if cl.RxCarte {
			defer wg.Done()               /// ???
			carte.AffHand(client, *jr)    ////
			carte.Aff_plateau_Pli(client) ////
			cte = findCarteJeu(client, cteJeu, *jr)

			if pl == common.MAXPLIS-1 && cte.Atout && cte.Ind == 1 {
				*petitAuBout = true
			}
			//#log.Println("CARTEFIND: ", cte) ///
			possible, msgError := carte.Choix_possible(client, entame, *jr, cte)
			if possible {
				if cte.Exc {
					client.Groupe.JoueurExc = *jr //  Memo Joueur fournissant EXC
				}

				carteOk(client, *jr, client.Groupe.JoueurExc, cte)

				if *i == 0 {
					*cteEnt = cte
				}
				carte.CoupMemo(client, *i, *jr, cte, *cteEnt, *atoutMax)
				if cte.Atout && cte.Ind > *atoutMax {
					*atoutMax = cte.Ind
				}

				cl.RxCarte = false
				*i++
				*jr = carte.Next_joueur(*jr)
				break
			} else {
				//#log.Println("JEU IMPPPPOSSSIBLEEEEEEEEEEEEEEE") ////
				msg := buildJsonMsg("action", "carteNOk", msgError, " ")
				SafeWriteJSON(cl, msg)
				break
			}
		}
	}
	////#log.Println(cte.Atout, cte.Ind, atoutMax)

	//}()  ///M
	//wg.Wait()   ///M
	//#log.Println("NEXTJOUEUR: ", *jr) ////

}

/*
Ecart si joueur not "Computer"
*/
func EcartGardeManu(client *common.Client, clPreneur *common.Client) {

	msg := buildJsonMsg("action", "ecartAsk", " ", " ")
	//#log.Println("EG: ", msg.Type, string(msg.Payload), " au client ", clPreneur.Nom)
	err := SafeWriteJSON(clPreneur, msg)
	if err != nil {
		//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", clPreneur.Nom, err)
	}
}

/*
Création de l'écart si "Garde"
*/
func EcartGarde(client *common.Client) {
	//#log.Println("ECART GARDE: ", client.Groupe.NomPreneur) ///

	/// rechercher cl en fonction du nom
	clPreneur := common.FindClientByName(client, client.Groupe.NomPreneur) ///
	//#log.Println("CLPRENEUR ", clPreneur.Nom, clPreneur.Pos)

	if clPreneur.Groupe.Enchere == "Garde" { //common.GARDE {
		//#log.Println("GARDE ", clPreneur.Auto)
		SendDog(client)

		carte.MajMemosChien(client)
		//carte.AffMemos(client) ///M
		if clPreneur.Auto {
			time.Sleep(3 * time.Second) // 10
			carte.EcartGardeComputer(clPreneur)
			//#log.Println("Apres ECART")
			//carte.AffChien(client) ////M
			//carte.AffHands(client) ////M

			msg := buildJsonMsg("action", "razChien", "", " ")
			client.Groupe.Messages <- msg
			SendHandClient(clPreneur) //////

			carte.InitMemosClient(clPreneur)
			carte.MajMemoClient(clPreneur)
			carte.MajMemosChienClient(clPreneur)
			//carte.AffMemos(client) ///M
		} else {
			//#log.Println("GARDE MANU")
			EcartGardeManu(client, clPreneur)

		}

	} else { ////
		msg := buildJsonMsg("action", "razEcart", " ", " ") ////
		clPreneur.Groupe.Messages <- msg                    ////
	} ////

	//SendDogClient(clPreneur) //
	// msg := buildJsonMsg("action", "razChien", "", " ")
	// client.Groupe.Messages <- msg
	//SendHandClient(clPreneur) //////

}

/*
Enchères des 4 joueurs
*/
func creaEncheres(client *common.Client) {
	var cl *common.Client

	client.Groupe.Enchere = "Passe"
	for j := range 4 {
		cl := common.FindClient(client, j)

		cl.RxEnch = false
		cl.OkEnch = false
		msg := buildJsonMsg("action", "Enchere", cl.Nom, " ") ////
		err := SafeWriteJSON(cl, msg)
		if err != nil {
			//#log.Printf("Erreur1 lors de l'envoi du message au client %s : %v", cl.Nom, err)
		}
	}

	jr := carte.Next_joueur(client.Groupe.Donneur) /////
	cl = common.FindClient(client, jr)
	cl.RxEnch = true
	cl.OkEnch = false
	//#log.Println("CREAENCHERESSTART ")

	time.Sleep(2 * time.Second) // attente que les dialogs soient lancés
	j := 0
	for j < 4 {
		if cl.RxEnch { //&& cl.OkEnch {
			if !cl.Auto {
				// askEnch
				time.Sleep(200 * time.Millisecond)
				log.Println("SEND ASKENCHERE")
				msg := buildJsonMsg("action", "askEnchere", cl.Nom, " ") ////
				err := SafeWriteJSON(cl, msg)
				if err != nil {
					log.Printf("Erreur2 lors de l'envoi du message au client %s : %v", client.Nom, err)
				}

				cl.RxEnch = false

				for {
					if cl.OkEnch { ////
						jr = carte.Next_joueur(jr) ///regrouper
						cl = common.FindClient(client, jr)
						cl.RxEnch = true
						cl.OkEnch = false
						log.Println("CREAENCHERES ", j, jr)
						j++
						break
					}
				}
				log.Println("BREAK")
				//cl.RxEnch = true  ///
				//cl.OkEnch = false ///

			} else { // Auto : Enchère Computer
				ench := carte.EncheresComputer(cl)
				if slices.Index(common.EnchVal, ench) > slices.Index(common.EnchVal, client.Groupe.Enchere) {
					client.Groupe.Enchere = ench
					client.Groupe.NomPreneur = cl.Nom
					msg := buildJsonMsg("action", "ackEnchere", client.Groupe.Enchere, cl.Nom)
					log.Println("ACKENCHAUTO: ", msg)
					client.Groupe.Messages <- msg

					time.Sleep(2 * time.Second) // 3s pour voir dernière enchère
				}
				jr = carte.Next_joueur(jr)
				cl = common.FindClient(client, jr)

				cl.RxEnch = true
				cl.OkEnch = false

				j++
			}
			if client.Groupe.Enchere == "Chelem" { // plus d'enchère possible
				break
			}
		}

		log.Println("NEXT ", jr)
	}

	log.Println("FINENCHERE")

	msg := buildJsonMsg("action", "endEnchere", client.Groupe.NomPreneur, client.Groupe.Enchere)
	client.Groupe.Messages <- msg
}

/*
Envoi de la Marque aux clients
*/
func sendScores(client *common.Client) {
	var pts [4]int

	for cl := range client.Groupe.Joueurs {
		pts[cl.Pos] = cl.Points
	}
	msg := buildJsonMsg("scores", "marque", pts)
	client.Groupe.Messages <- msg
}

/*
Envoi message carteAsk pour demander le jeu d'une carte
*/
func askClient(client *common.Client, jr int) (cl *common.Client) {
	cl = common.FindClient(client, jr)
	msg := buildJsonMsg("int3", "carteAsk", jr, 0, 0)
	err := SafeWriteJSON(cl, msg)
	if err != nil {
		//#log.Printf("Erreur lors de l'envoi du message au client %s : %v", client.Nom, err)
	}
	//#log.Printf("Envoi carteask au client %s :", cl.Nom)
	return cl
}

/*
Enregistrement carte si Jeu Possible
*/
func carteOk(client *common.Client, jr int, jExc int, cte common.Carte) {
	var ic Card
	//#log.Println("JEU POSSSIBLEEEEEEEE", jr, cte) ////

	client.Groupe.Pli[jr] = cte
	carte.Raz_carte(client, jr, cte)
	//carte.VisuPli(client.Groupe) ////

	ic.Genre, ic.Value = CardToClient(cte)
	msg := buildJsonMsg("int3", "carteOk", jr, ic.Genre, ic.Value)
	client.Groupe.Messages <- msg
	//time.Sleep(1 * time.Second) //////essai

}

/*
Recherche Gagnant Pli
Ajout aux Plis du Gagnant (sauf EXC)
*/
func EnrGagnantPli(client *common.Client, entame, jExc int) int {
	g := carte.GagnantPli(client.Groupe.Pli, entame)
	///Enregistrer plis
	for _, cte := range client.Groupe.Pli {
		if jExc >= 0 && cte.Exc {
			cl := common.FindClient(client, jExc)
			cl.Plis = append(cl.Plis, cte)
		} else {
			cl := common.FindClient(client, g)
			cl.Plis = append(cl.Plis, cte)
		}

	}

	carte.AffPlis(client) /////
	// msg pour effacement pli
	msg := buildJsonMsg("action", "razPli", " ", " ")
	client.Groupe.Messages <- msg
	carte.RazPli(client)

	return g
}
