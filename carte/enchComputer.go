package carte

import (
	"Tarot_Go_Server/common"
	"fmt"
	"slices"
)

//	A Adapter

const (
	NIV_GARDE       = 52
	NIV_SANSCHIEN   = 68
	NIV_CONTRECHIEN = 75
	NIV_CHELEM      = 90
)

/*
 */
func NbAtoutsExc(client *common.Client, hd []common.Carte) (nb int) {
	nb = 0
	for _, h := range hd {
		if h.Atout || h.Exc {
			nb++
		}
	}
	return nb
}

/*
 */
func NbAtouts(client *common.Client, hd []common.Carte) (nb int) {
	nb = 0
	for _, h := range hd {
		if h.Atout {
			nb++
		}
	}
	return nb
}

/*
 */
func NbRois(client *common.Client, hd []common.Carte) (nb int) {
	nb = 0
	for _, h := range hd {
		if !h.Atout && h.Ind == 14 {
			nb++
		}
	}
	return nb
}

/*
Evaluation suivant présence de Bouts (Exc, 1, 21)
*/
func EnchBouts(client *common.Client) (ev int) {
	ev = 0

	for i := range 18 {
		if client.Hand[i].Exc {
			ev += 8
		} else if client.Hand[i].Atout {
			if client.Hand[i].Ind == 21 {
				ev += 10
			} else if client.Hand[i].Ind == 1 {
				nb_atout := NbAtouts(client, client.Hand)
				//#log.Println("NBATOUTS: ", nb_atout) ///
				if nb_atout >= 7 {
					ev += 9
				} else if nb_atout == 6 {
					ev += 7
				} else if nb_atout == 5 {
					ev += 5
				}
			}
		}
	}
	return ev
}

/*
EValuation Présence d'honneurs (V, C, D, R) dans une couleur
*/
func EnchCoulHonneurs(cl *common.Client, col int) (ev int) {

	var mcol [14]int
	ev = 0

	mcol = cl.Memo[cl.Pos].Colors[col]

	if mcol[13] == HAS && mcol[12] == HAS { // R +D
		ev += 10
	} else if mcol[13] == HAS { // R
		ev += 6
	} else if mcol[12] == HAS { // D
		ev += 3
	}

	if mcol[11] == HAS { //  C
		ev += 2
	}
	if mcol[10] == HAS { //  V
		ev += 1
	}
	return ev
}

/*
EValuation Présence d'honneurs (V, C, D, R)
*/
func EnchHonneurs(client *common.Client) (ev int) {
	ev = 0
	for col := range 4 {
		ev += EnchCoulHonneurs(client, col)
	}
	return ev
}

/*
Evaluation Distribution dans une couleur
*/
func EnchCoulDistrib(cl *common.Client, col int) (ev int) {

	var mcol [14]int
	ev = 0

	mcol = cl.Memo[cl.Pos].Colors[col]

	longue := 0
	for n := range 14 {
		if mcol[n] == HAS {
			longue++
		}
	}

	if longue == 0 { //  Coupe
		ev += 6
	} else if longue == 1 { //  Singleton
		ev += 3
	} else if longue == 5 { //  5 cartes
		ev += 5
	} else if longue == 6 { //  6 cartes
		ev += 7
	} else if longue >= 7 { // + de 6 cartes
		ev += 9
	}
	return ev
}

/*
Evaluation Distribution (longue, coupe, singleton)
*/
func EnchDistribution(cl *common.Client) (ev int) {
	ev = 0
	for col := range 4 {
		ev += EnchCoulDistrib(cl, col)
	}
	return ev
}

/*
Evaluation Atouts (nb, nb atouts majeurs, suites)
*/
func EnchAtouts(client *common.Client) (ev int) {
	var atouts, atoutsMaj []int
	ev = 0
	nbAt := 0
	nbAtSuite := 0
	for i := range 18 {
		if client.Hand[i].Atout {
			nbAt++
			atouts = append(atouts, client.Hand[i].Ind)
			if client.Hand[i].Ind > 15 { //  atouts majeurs
				ev += 2
				atoutsMaj = append(atoutsMaj, client.Hand[i].Ind)
			}
		}
		if client.Hand[i].Exc {
			nbAt++
		}
	}
	if nbAt > 4 {
		ev += nbAt * 2
	}
	// inverser atouts
	slices.Reverse(atouts)

	//  Atouts majeurs complementaires
	for i := 0; i < len(atouts); i++ {
		if atouts[i] < 19 && i > 0 {
			if atouts[i-1]-atouts[i] > 1 {
				break
			}
			if atouts[i] < 16 {
				atoutsMaj = append(atoutsMaj, client.Hand[i].Ind)
			}
		}
	}
	slices.Reverse(atoutsMaj)
	ev += len(atoutsMaj) * 2

	// Atouts majeurs dans suite
	for i := 0; i < len(atoutsMaj); i++ {
		if (i < len(atoutsMaj)-1 && atoutsMaj[i]-atoutsMaj[i+1] == 1) || (i > 0 && atoutsMaj[i-1]-atoutsMaj[i] == 1) {
			nbAtSuite++
		}

	}
	ev += nbAtSuite

	return ev
}

/*
Recherche meilleure Enchère
Return "Passe" ou "Garde" ou "Sans Chien" ou "Contre Chien" ou "Chelem"
*/
func EncheresComputer(client *common.Client) (ench string) {
	var ev = 0

	ev += EnchBouts(client)
	//#log.Println("EVBOUTS: ", ev) ///
	ev += EnchHonneurs(client)
	//#log.Println("EVHONNEURSS: ", ev) ///
	ev += EnchDistribution(client)
	//#log.Println("EVDISTRI: ", ev) ///
	ev += EnchAtouts(client)
	//#log.Println("EVATOUTS: ", ev) ///

	switch {
	case ev < NIV_GARDE:
		ench = common.EnchVal[0] // Passe
	case ev >= NIV_GARDE && ev < NIV_SANSCHIEN: //ev >= 50 && ev < 70:
		ench = common.EnchVal[1] // Garde
	case ev >= NIV_SANSCHIEN && ev < NIV_CONTRECHIEN: //ev >= 70 && ev < 80
		ench = common.EnchVal[2] // Sans Chien
	case ev >= NIV_CONTRECHIEN && ev < NIV_CHELEM: //ev >= 80 && e < 90:
		ench = common.EnchVal[3] // Contre Chien
	default: // >= 90
		ench = common.EnchVal[4] // Chelem
	}

	fmt.Println("Joueur: ", client.Pos, "  Enchère: ", ench, " EV: ", ev) ///

	return ench /////
}
