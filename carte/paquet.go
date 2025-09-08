package carte

import (
	"Tarot_Go_Server/common"
	"fmt"
	"math/rand"
)

type GenreValue struct {
	Genre int
	Value int
}

/*
Récupération genre et val carte pour envoi au Client
*/
// func CardToClient(cte common.Carte) (genre, val int) {
// 	if cte.Exc {
// 		return EXCUSE, 0
// 	} else if cte.Atout {
// 		return ATOUT, cte.Ind - 1 // paquet 1..21
// 	} else {
// 		return cte.Color, cte.Ind - 1 // paquet 1..15
// 	}
// }

/*
Initialisation des cartes du Paquet
Return Paquet
*/
func Init_paquet() (p common.Paquet) {
	c := 0

	// Couleurs
	for j := range 4 {
		for i := 1; i < 15; i++ {
			p[c].Color = j

			switch i {
			case 11:
				p[c].Val = 3
			case 12:
				p[c].Val = 5
			case 13:
				p[c].Val = 7
			case 14:
				p[c].Val = 9
			default:
				p[c].Val = 1
			}
			p[c].Ind = i
			c++
		}
	}
	// Atouts
	for i := 1; i < 22; i++ {
		p[c].Atout = true
		if i == 1 || i == 21 {
			p[c].Bout = true
			p[c].Val = 9
		} else {
			p[c].Val = 1
		}
		p[c].Ind = i
		c++
	}

	// Excuse
	p[c].Exc = true
	p[c].Bout = true
	p[c].Val = 9
	c++
	return p
}

/*
 */
func Find_carte_in_paquet(paq common.Paquet, exc, atout bool, color, ind int) (cte common.Carte, err error) {
	for _, cte = range paq {
		if exc && cte.Exc == exc {
			return cte, nil
		} else if atout && cte.Atout {
			if cte.Ind == ind {
				return cte, nil
			}
		} else if !atout && !cte.Atout {
			if cte.Color == color && cte.Ind == ind {
				return cte, nil
			}
		}
	}
	return cte, fmt.Errorf("carte incorrecte")

}

/*
 */
func Cal_val_paquet(paq common.Paquet) (total int) {
	total = 0
	for _, cte := range paq {
		total += cte.Val
	}
	return total / 2
}

/*
Mélanger les cartes  *Paquet
*/
func Melanger_paquet(paq common.Paquet) common.Paquet {
	rand.Shuffle(len(paq), func(i, j int) { paq[i], paq[j] = paq[j], paq[i] })
	return paq
}

/*
Couper  *Paquet
*/
func Couper_paquet(paq common.Paquet) common.Paquet {
	var tmp []common.Carte

	//  coupe après 3 cartes min et 3 cartes avant la fin max
	rnd := rand.Intn(75-4) + 4

	for i := rnd; i < 78; i++ {
		tmp = append(tmp, paq[i])
	}
	for i := range rnd {
		tmp = append(tmp, paq[i])
	}

	copy(paq[:], tmp[:])
	return paq
}

/*
Reconstitution du paquet de cartes  *Paquet
avec les Mains et le Chien
*/
func Reconst_Hand_Chien(client *common.Client, p common.Paquet) {
	i := 0
	for cl, _ := range client.Groupe.Joueurs {
		for h := range 18 {
			p[i] = cl.Hand[h]
			i++
		}
	}
	for c := range 6 {
		p[i] = client.Groupe.Chien[c]
		i++
	}
}

/*
Reconstitution du paquet de cartes  *Paquet
avec les Plis et le Chien
*/
func Reconst_Plis_Chien(client *common.Client, paq *common.Paquet) {
	i := 0

	for j := range 4 {
		cl := common.FindClient(client, j)
		for _, r := range cl.Plis {
			paq[i] = r
			i++
		}
	}
	for c := range 6 {
		paq[i] = client.Groupe.Chien[c]
		i++
	}
	//  pour test avec MAXPLIS <18
	for j := range 4 {
		cl := common.FindClient(client, j)
		for _, r := range cl.Hand {
			paq[i] = r
			i++
		}
	}
}

// // pour test : provisoire
/*
Reconstitution du paquet de cartes  *Paquet
avec les Mains, Plis et le Chien
*/
// func Reconst_Hand_Plis_Chien(client *common.Client, paq *common.Paquet) {
// 	i := 0
// 	// Mains
// 	for cl, _ := range client.Groupe.Joueurs {
// 		for h := range 18 - common.MAXPLIS { //// 18
// 			paq[i] = cl.Hand[h]
// 			i++
// 		}
// 	}
// 	// Plis
// 	for j := range 4 {
// 		cl := common.FindClient(client, j)
// 		for _, r := range cl.Plis {
// 			paq[i] = r
// 			i++
// 		}
// 	}
// 	// Chien
// 	for c := range 6 {
// 		paq[i] = client.Groupe.Chien[c]
// 		i++
// 	}
// }

/*
 */

func Reconst_Chien(client *common.Client, paq *common.Paquet, i int) {
	for c := range 6 {
		paq[i] = client.Groupe.Chien[c]
		i++
	}
}
