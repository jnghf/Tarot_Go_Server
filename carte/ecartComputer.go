package carte

import (
	"Tarot_Go_Server/common"
	"log"
	"slices"

	"fmt"
)

// type Longue struct {
// 	Couleur    int
// 	Nb         int
// 	Nb_honneur int
// 	Cte        []common.Carte
// 	Roi        bool
// 	Dame       bool
// 	Cavale     bool
// 	Valet      bool
// }

// /*
// Création du tableau d'une couleur
// Analyse des couleurs dans main + chien
// */
// func Longue_color(hand []common.Carte, color int) (l Longue) {
// 	l.Nb = 0
// 	l.Nb_honneur = 0
// 	l.Couleur = color
// 	for _, c := range hand {
// 		if !c.Exc && !c.Atout && c.Color == color {
// 			l.Nb++
// 			l.Cte = append(l.Cte, c)
// 			switch c.Ind {
// 			case 14:
// 				l.Roi = true
// 				l.Nb_honneur++
// 			case 13:
// 				l.Dame = true
// 				l.Nb_honneur++
// 			case 12:
// 				l.Cavale = true
// 				l.Nb_honneur++
// 			case 11:
// 				l.Valet = true
// 				l.Nb_honneur++
// 			}
// 		}
// 	}

// 	return l
// }

// /*
// Création du tableau des 4 couleurs
// Les couleurs sont mémorisées dans un tableau de 4 élémentsq
// Le tableau est trié dans l'ordre de Nb cartes puis de Nb Honneurs
// Chaque couleur est triée dans l'ordre ascendant (1 -> R)
// */
// func Longues_color(hand []common.Carte) (l [4]Longue) {
// 	// for col := 0; col < 4; col++ {
// 	for col := range 4 {
// 		l[col] = Longue_color(hand, col)

// 	}
// 	// trier longue par Nb puis Nb_honneur
// 	sort.Slice(l[:], func(i, j int) bool { // [:] array
// 		if l[i].Nb == l[j].Nb {
// 			return l[i].Nb_honneur < l[j].Nb_honneur
// 		}
// 		return l[i].Nb < l[j].Nb
// 	})

// 	return l
// }

/*
Ecart carte vers le chien
*/
func Ecart(dog []common.Carte, lc Longue, pos, n int) []common.Carte {
	//#log.Println("ECART ", lc, pos, n)
	for i := range n {
		if (pos + i) < len(lc.Cte) { ///S
			dog = append(dog, lc.Cte[pos+i])
		} ///S
	}
	return dog
}

/*
Analyse des longues
pour le création de l'écart
---------------------------
A améliorer
*/
func AnalyseEcart(lc [4]Longue, dog []common.Carte) []common.Carte {
	for col := range 4 {
		switch {
		case lc[col].Nb == 1:
			if !lc[col].Roi {
				dog = Ecart(dog, lc[col], 0, 1)
			}
		case lc[col].Nb == 2:
			if lc[col].Roi {
				if !lc[col].Dame {
					dog = Ecart(dog, lc[col], 0, 1)
				}
			} else {
				dog = Ecart(dog, lc[col], 0, 2)
			}
		case lc[col].Nb == 3:
			if lc[col].Roi {
				if lc[col].Dame {
					dog = Ecart(dog, lc[col], 0, 1)
				} else {
					dog = Ecart(dog, lc[col], 0, 2)
				}
			} else {
				dog = Ecart(dog, lc[col], 0, 3)
			}
		case lc[col].Nb == 4:
			if lc[col].Roi {
				if lc[col].Dame {
					dog = Ecart(dog, lc[col], 0, 2)
				} else {
					dog = Ecart(dog, lc[col], 0, 3)
				}
			} else {
				if lc[col].Nb_honneur > 1 {
					dog = Ecart(dog, lc[col], 2, 2)
					// cartes honneurs prioritaires
					dog = Ecart(dog, lc[col], 0, 2)
				} else {
					dog = Ecart(dog, lc[col], 0, 4)
				}
			}
		case lc[col].Nb > 4: ////  pour essai
			l := len(dog)
			if l < 6 { ///?
				dog = Ecart(dog, lc[col], 0, 6-l) ////?
			}
		}

	}
	//  Limiter le chien à 6 cartes
	if len(dog) > 6 {
		dog = dog[:6]
		//break
		//#log.Println("CHIEN >6 ", len(dog))
	}

	/// a supprimer
	if len(dog) < 6 { ///D
		log.Fatal("CHIEN <> ", len(dog)) ///D
	} ///D

	return dog
}

/*
Création Ecart Computer
Preneur si "Garde"
*/
func EcartGardeComputer(clPreneur *common.Client) {
	var dog []common.Carte
	var lc [4]Longue

	//#log.Println("ECARTGARDECOMPUTER: ", clPreneur.Nom) ///
	// hand = main + chien
	hand := append(clPreneur.Hand, clPreneur.Groupe.Chien...)
	// trier hand
	hand = TrierCartes(hand)
	AffMainChien(hand) ///

	//  Impropable: Atouts + Rois en surnombre
	//  supprimer atouts (pas de Roi - pas de Bout)
	//#nbAtExc := NbAtoutsExc(clPreneur, hand)
	//#log.Println("NBATEXC: ", nbAtExc) ///
	//#nbRois := NbRois(clPreneur, hand) ///
	//#log.Println("NBROIS: ", nbRois)   ///
	for nb := NbAtoutsExc(clPreneur, hand) + NbRois(clPreneur, hand); nb > 18; nb-- {
		//for i, c := range hand {
		for _, c := range hand {
			if c.Atout && c.Ind > 1 {
				// effacement atout (non Bout) de hand
				//slices.Delete(hand, i, i+1)
				dog = append(dog, c)
				break
			}
		}
	}
	fmt.Println("FIN ATOUTS SURNOMBRE")
	//  ************************************************

	lc = Longues_color(hand)
	fmt.Println("Longues Couleur: ", lc)

	// analyse longues
	dog = AnalyseEcart(lc, dog)
	AffMainChien(hand) ///
	// Effacement de hand des cartes ajoutées à dog (max 6)
	for _, cd := range dog {
		for j, ch := range hand {
			if cd == ch {
				slices.Delete(hand, j, j+1)
			}
		}
	}

	AffMainChien(hand) ///
	AffMainChien(dog)  ///
	// copie des nouveaux chien et main du preneur dans struct common
	// Redimensionner slice hand à 18
	newHand := make([]common.Carte, 18)
	copy(newHand, hand)
	clPreneur.Hand = newHand
	// //#log.Println("LEN Hand", len(clPreneur.Hand), "LEN hand", len(hand))  ////
	clPreneur.Groupe.Chien = dog
}

/*
Procédure temporaire pour afficher une main ou un chien
*/
func AffMainChien(hd []common.Carte) { ///D
	for _, c := range hd {
		sc := AfficherCarte(c, true)
		fmt.Printf("%s", sc)
	}
	fmt.Println()
}
