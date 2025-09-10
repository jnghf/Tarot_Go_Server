package carte

import (
	"Tarot_Go_Server/common"

	"fmt"
	"math/rand"
)

/*
 */
func meilleur_coup(poss []common.Carte, nb int) (c common.Carte) {
	// choix alétoire d'un coup possible pour TEST
	rnd := rand.Intn(nb) //
	return poss[rnd]     //
}

/*
 */
func Choix_auto(client *common.Client, entame, jr int) (c common.Carte) {
	// début le 19/02/2022
	// Etude à poursuivre
	var poss []common.Carte

	nb := 0
	for _, c := range client.Hand {
		possible, _ := Choix_possible(client, entame, jr, c)
		if possible {
			poss = append(poss, c)
			nb++
			//fmt.Println("Choixauto: ", c)
		}
	}
	//
	if petit_dispo(client, jr) {
		fmt.Println(StringPosit[jr], " Petit dispo pour chasse")
	} else {
		fmt.Println(StringPosit[jr], " Petit non dispo")
	}
	c = meilleur_coup(poss, nb)
	//fmt.Println("OK ", jr, "  ", poss)
	return c
}
