package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"log"
	"math/rand"
	"time"
)

/************************************************************************************
*	Procédure je IA (Computer)
*					CETTE PROCEDURE NE TRICHE PAS !
*   ELLE ANALYSE SEULEMENT LES DONNÉES CONNUES DU JOUEUR CONCERNÉ
*		- Main du Joueur
*		- Cartes déjà jouées
*		- Chien si connu ("Garde")
*************************************************************************************/

func JeuIA(client *common.Client, cteEnt *common.Carte, pl, entame int, nPli, jr, iJr, atoutMax *int, petitAuBout *bool) {
	var cte common.Carte

	//fmt.Println("JEUIA ", pl, *entame, *jr)

	cl := common.FindClient(client, *jr)
	//-----------------------------------------

	//cVal := IACartesValides(cl, *entame, *jr)
	//log.Println("Cartes Valides: ", cVal)
	//log.Println("MAX ATOUT: ", IAFindMaxAtout(cl))
	//log.Println("MIN ATOUT: ", IAFindMinAtout(cl))

	//cte := CarteAlea(client, cl, *entame, *jr)
	//************************************************************************
	// log.Println(cl.Pos, " Couleur 0: ", IsCouleurPleine(cl.Hand, 0, 5))
	// log.Println(cl.Pos, " Couleur 1: ", IsCouleurPleine(cl.Hand, 1, 5))
	// log.Println(cl.Pos, " Couleur 2: ", IsCouleurPleine(cl.Hand, 2, 5))
	// log.Println(cl.Pos, " Couleur 3: ", IsCouleurPleine(cl.Hand, 3, 5))

	// log.Println(cl.Pos, "LongueCreuse: ", IsLongueCreuse(cl.Hand, 0, 4))
	// log.Println(cl.Pos, "LongueCreuse: ", IsLongueCreuse(cl.Hand, 1, 4))
	// log.Println(cl.Pos, "LongueCreuse: ", IsLongueCreuse(cl.Hand, 2, 4))
	// log.Println(cl.Pos, "LongueCreuse: ", IsLongueCreuse(cl.Hand, 3, 4))

	// log.Println(cl.Pos, " Couleur forte: ", IsCouleurForte(cl.Hand, 0, 5, 2))
	// log.Println(cl.Pos, " Couleur forte: ", IsCouleurForte(cl.Hand, 1, 5, 2))
	// log.Println(cl.Pos, " Couleur forte: ", IsCouleurForte(cl.Hand, 2, 5, 2))
	// log.Println(cl.Pos, " Couleur forte: ", IsCouleurForte(cl.Hand, 3, 5, 2))

	// log.Println(cl.Pos, " NbFaiblesAtouts: ", NbFaiblesAtouts(cl.Hand, 10)) // jusqu'au 11

	// log.Println(cl.Pos, " PoidsCouleur: ", PoidsCouleur(cl.Hand, 0))
	// log.Println(cl.Pos, " PoidsCouleur: ", PoidsCouleur(cl.Hand, 1))
	// log.Println(cl.Pos, " PoidsCouleur: ", PoidsCouleur(cl.Hand, 2))
	// log.Println(cl.Pos, " PoidsCouleur: ", PoidsCouleur(cl.Hand, 3))

	// log.Println(cl.Pos, " FaibleCouleur: ", IsCouleurFaible(cl.Hand, 0))
	// log.Println(cl.Pos, " FaibleCouleur: ", IsCouleurFaible(cl.Hand, 1))
	// log.Println(cl.Pos, " FaibleCouleur: ", IsCouleurFaible(cl.Hand, 2))
	// log.Println(cl.Pos, " FaibleCouleur: ", IsCouleurFaible(cl.Hand, 3))

	// log.Println(cl.Pos, " NbCoulPleines: ", NbCouleursPleines(cl.Hand, 5))
	// log.Println(cl.Pos, " NbCoulFortes: ", NbCouleursFortes(cl.Hand, 5, 2))

	// log.Println(cl.Pos, " CoulMaitre: ", IsCouleurMaitre(cl, 0, 13))
	// log.Println(cl.Pos, " CoulMaitre: ", IsCouleurMaitre(cl, 1, 13))
	// log.Println(cl.Pos, " CoulMaitre: ", IsCouleurMaitre(cl, 2, 12))
	// log.Println(cl.Pos, " CoulMaitre: ", IsCouleurMaitre(cl, 0, 12))
	// log.Println(cl.Pos, " CoulMaitre: ", IsCouleurMaitre(cl, 1, 12))
	// log.Println(cl.Pos, " CoulMaitre: ", IsCouleurMaitre(cl, 3, 12))

	//***********************************************************************

	preneur := common.FindPreneurByName(client, client.Groupe.NomPreneur)
	if *jr == preneur {
		cte = IAPreneur(client, cl, entame, *nPli, *jr, *iJr)         /// adapter parametres
		if !cte.Exc && !cte.Atout && cte.Color == 0 && cte.Ind == 0 { /////
			log.Fatal("CTENULLE PRE ", cte) /////
		} /////
	} else {
		cte = IADefenseur(client, cl, entame, *jr, *iJr)              /// adapter parametres
		if !cte.Exc && !cte.Atout && cte.Color == 0 && cte.Ind == 0 { ////
			log.Fatal("CTENULLE DEF ", cte) /////
		} ////
	}

	//-----------------------------------------
	if cte.Exc {
		client.Groupe.JoueurExc = *jr //  Memo Joueur fournissant EXC
	}

	//  enregistrement Coup
	carteOk(cl, *jr, client.Groupe.JoueurExc, cte)

	if *nPli == 0 {
		*cteEnt = cte
	}
	carte.CoupMemo(client, *nPli, *jr, cte, *cteEnt, *atoutMax)
	if cte.Atout && cte.Ind > *atoutMax {
		*atoutMax = cte.Ind
	}

	*nPli++
	*jr = carte.Next_joueur(*jr)

	time.Sleep(400 * time.Millisecond)
}

// Provisoire: pour essai initial
// tirage au sort d'une carte dans "Main"
func CarteAlea(cl *common.Client, entame, jr int) (cte common.Carte) {
	for {
		cte := cl.Hand[rand.Intn(len(cl.Hand))] //// pour essai

		possible, _ := carte.Choix_possible(cl, entame, jr, cte) ///error
		if possible {
			return cte
		}
	}
}

func IAPointsPli(cl *common.Client) (pts int) {
	for _, cte := range cl.Groupe.Pli {
		if !cte.Exc {
			pts += cte.Val
		}
	}
	return pts
}

/*
 */
func IACartesValides(cl *common.Client, entame, jr int) []common.Carte {
	var ctesValides []common.Carte

	for _, cte := range cl.Hand {
		possible, _ := carte.Choix_possible(cl, entame, jr, cte)
		if possible {
			ctesValides = append(ctesValides, cte)
		}
	}
	return ctesValides
}

/*
 */
func IAFindMaxAtout(cl *common.Client) common.Carte {
	var cteMax common.Carte
	max := 0
	for _, cte := range cl.Hand {
		//log.Println("FINDMAX ", cte)
		if cte.Atout && cte.Ind > max {
			max = cte.Ind
			cteMax = cte
		}
	}
	return cteMax
}

// func IAFindMedAtout(cl *common.Client) common.Carte {
// 	return cl.Hand[len(cl.Hand)/2]
// }

/*
 */
func IAFindMinAtout(cl *common.Client) common.Carte {
	var cteMin common.Carte
	min := 22
	for _, cte := range cl.Hand {
		if cte.Atout && cte.Ind < min {
			min = cte.Ind
			cteMin = cte
		}
	}
	return cteMin
}

/*
 */
func IAAtoutsMaitres(cl *common.Client) int {
	var atMaitres int

	j := cl.Pos
	jn := carte.Next_joueur(j) // autre joueur
	for i := 20; i >= 0; i-- {
		if cl.Memo[j].Atout[i] == carte.HAS {
			atMaitres++
		} else if cl.Memo[jn].Atout[i] == carte.HNOT {
			continue
		} else {
			return atMaitres
		}
	}
	return atMaitres
}

/*
 */
func NbAtouts(cl *common.Client) int {
	var nbAtouts int

	j := cl.Pos
	for i := range 21 {
		if cl.Memo[j].Atout[i] == carte.HAS {
			nbAtouts++
		}
	}
	return nbAtouts
}

func IAStartStopChasse(cl *common.Client) {
	//nonJoues := IAAtoutsNonJoues(cl)
	nbAt := NbAtouts(cl) //- ((21 - nonJoues) / 3)
	nbMt := IAAtoutsMaitres(cl)

	j := cl.Pos
	if !cl.Chasse {
		switch nbAt {
		case 7:
			if nbMt >= 5 {
				cl.Chasse = true
			}
		case 8, 9:
			if nbMt == 4 && cl.Memo[j].Atout[15] == carte.HAS { // 4 maitres + 16
				cl.Chasse = true
			}
		case 10:
			if nbMt >= 4 {
				cl.Chasse = true
			}
		case 11:
			if nbMt == 3 && cl.Memo[j].Atout[16] == carte.HAS { // 3 maitres + 17
				cl.Chasse = true
			}
		case 12:
			if nbMt == 3 && (cl.Memo[j].Atout[16] == carte.HAS ||
				(cl.Memo[j].Atout[15] == carte.HAS && cl.Memo[j].Atout[14] == carte.HAS)) { // 3 maitres + 17 ou 15,16
				cl.Chasse = true
			}
		case 13, 14:
			if nbMt >= 3 {
				cl.Chasse = true
			}
		case 15:
			if nbMt == 2 && cl.Memo[j].Atout[17] == carte.HAS { // 4 maitres + 18
				cl.Chasse = true
			}
		case 16:
			if nbMt == 2 && (cl.Memo[j].Atout[17] == carte.HAS ||
				(cl.Memo[j].Atout[16] == carte.HAS && cl.Memo[j].Atout[15] == carte.HAS)) { // 3 maitres + 17 ou 15,16
				cl.Chasse = true
			}
		case 17:
			if nbMt >= 2 {
				cl.Chasse = true
			}
		case 18:
			if cl.Memo[j].Atout[20] == carte.HAS {
				cl.Chasse = true
			}
		}
	} else if nbMt == 0 {
		cl.Chasse = false
	}

}

/*
 */
func IAAtoutsNonJoues(cl *common.Client) int {
	var nonJoues int

	j := cl.Pos

	for i := range 21 {
		jn := carte.Next_joueur(j) // autre joueur
		for n := 0; n < 3; n++ {
			if cl.Memo[jn].Atout[i] == carte.UNK {
				nonJoues++
				break
			}
			jn = carte.Next_joueur(jn)
		}
	}
	return nonJoues
}
