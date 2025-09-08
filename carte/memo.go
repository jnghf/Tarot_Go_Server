package carte

import (
	"Tarot_Go_Server/common"
	"fmt"

	"math/rand"
	"sort"
)

/**************************************************************************
Mémorisation pour chaque joueur des coups possibles ou impossibles
Les tables Memo sont mises à jour :
	- lors de la distribution,
	- lors de l'écart (si Garde),
	- et au fur et à mesure des plis joués.
Chaque joueur connait:
	- les cartes qu'ils peut jouer,
	- et surtout les cartes que chaque adversaire ne peut pas detenir.
	Par ex:
		- si un joueur ne monte pas, on en déduit qu'il n'a pas
		  d'atout supérieur à ceux du pli en cours,
		- s'il ne fournit pas une couleur, pas de cartes dans cette couleur,
		- ...

****************************************************************************/

// func Add_carte_Pli(client *common.Client, jr int, c common.Carte) {
// 	client.Groupe.Pli[jr] = c
// 	Raz_carte(client, jr, c)
// }

const (
	HNOT = iota
	UNK
	HAS
)

func Raz_carte(client *common.Client, jr int, c common.Carte) {
	cl := common.FindClient(client, jr)
	for idx, v := range cl.Hand {
		if v.Atout == c.Atout && v.Color == c.Color && v.Ind == c.Ind && v.Exc == c.Exc {
			cl.Hand = append(cl.Hand[0:idx], cl.Hand[idx+1:]...)
		}
	}
	RazCarteMemo(client, c)
}

/*  */
func AddCarte(client *common.Client, jr int, c common.Carte) {
	client.Hand = append(client.Hand, c)

}

func Add_carte_Chien(client *common.Client, c common.Carte) {
	client.Groupe.Chien = append(client.Groupe.Chien, c)
}

func Add_carte_Chien_index(client *common.Client, paquet common.Paquet, index int) {
	client.Groupe.Chien = append(client.Groupe.Chien, paquet[index])
}

func Add_3_cartes(client *common.Client, paquet common.Paquet, j int, index int) {
	for i := 0; i < 3; i++ {
		AddCarte(client, j, paquet[index+i])
	}
}

/*
Initialisation des tables Memo d'un joueur
*/
func InitMemosClient(cl *common.Client) {
	var flag int

	for m := range 4 {
		if m == cl.Pos {
			flag = HNOT
		} else {
			flag = UNK
		}
		//cl.Memo[m].Exc = (m != cl.Pos)
		cl.Memo[m].Exc = flag
		for a := range 21 {
			//cl.Memo[m].Atout[a] = (m != cl.Pos)
			cl.Memo[m].Atout[a] = flag
		}
		for col := range 4 {
			for c := range 14 {
				//cl.Memo[m].Colors[col][c] = (m != cl.Pos)
				cl.Memo[m].Colors[col][c] = flag
			}
		}
	}

}

/*
Initialisation des tables Memo des 4 joueurs
*/
func InitMemos(client *common.Client) {
	for cl, _ := range client.Groupe.Joueurs {
		InitMemosClient(cl)
	}
}

/*
Marquage en table Memo du coup joué
et des coups impossibles
*/
func CoupMemo(client *common.Client, i, jr int, cte, cteEnt common.Carte, atoutMax int) {
	//  Raz carte jouée
	RazCarteMemo(client, cte)

	// Pas le premier coup et pas le second si le premier == Exc
	if i != 0 && !(i == 1 && cteEnt.Exc) {
		if cteEnt.Atout {
			//#log.Println("ENTAME ATOUT")
			if !cte.Atout && !cte.Exc {
				// Atout demandé non fourni  ->  Raz atouts du joueur
				//#log.Println("ATOUT NON FOURNI")
				RazAtoutsJoueurMemo(client, jr)
			} else if !cte.Exc {
				//#log.Println("CARTE ATOUT", cte.Ind, atoutMax)
				if cte.Ind < atoutMax {
					//#log.Println("ATOUT < MAXATOUT")
					RazAtoutsUpJoueurMemo(client, jr, atoutMax)
				}
			}

		} else if !cteEnt.Atout && !cteEnt.Exc {
			if cte.Atout {
				//  couleur demandée coupée
				RazCouleurJoueurMemo(client, jr, cteEnt.Color)
				if cte.Ind < atoutMax {
					//  couleur demandée coupée et atout non monté
					// Raz atouts > atoutMax du joueur
					RazAtoutsUpJoueurMemo(client, jr, atoutMax)
				}
			} else if cteEnt.Color != cte.Color {
				// couleur demandée non fournie et non coupée
				// Raz couleur du joueur
				RazCouleurJoueurMemo(client, jr, cteEnt.Color)
			}
		}
	}

	//AffMemos(client) ///D
}

/*
Raz Memo de la carte jouée
*/
func RazCarteMemo(client *common.Client, c common.Carte) {
	for cl := range client.Groupe.Joueurs {
		for j := range 4 {
			if c.Exc {
				cl.Memo[j].Exc = HNOT
			} else if c.Atout {
				cl.Memo[j].Atout[c.Ind-1] = HNOT
			} else {
				cl.Memo[j].Colors[c.Color][c.Ind-1] = HNOT
			}
		}
	}
}

/*
Raz tous les atouts d'un joueur des tables Memo
*/
func RazAtoutsJoueurMemo(client *common.Client, jr int) {
	for cl, _ := range client.Groupe.Joueurs {
		for j := range 4 {
			if jr == j {
				for a := range 21 {
					cl.Memo[j].Atout[a] = HNOT
				}
			}
		}
	}
}

/*
Raz tous les atouts supérieurs à atoutMax d'un joueur des tables Memo
*/
func RazAtoutsUpJoueurMemo(client *common.Client, jr, atoutMax int) {
	for cl, _ := range client.Groupe.Joueurs {
		for j := range 4 {
			if jr == j {
				for a := atoutMax; a < 21; a++ {
					cl.Memo[j].Atout[a] = HNOT
				}
			}
		}
	}
}

/*
Raz toute une couleur d'un joueur des tables Memo
*/
func RazCouleurJoueurMemo(client *common.Client, jr int, coul int) {
	for cl, _ := range client.Groupe.Joueurs {
		for j := range 4 {
			if jr == j {
				for a := range 14 {
					cl.Memo[j].Colors[coul][a] = HNOT
				}
			}
		}
	}
}

/*
Add carte en tables Memo
*/
func AddCarteMemos(cl *common.Client, c common.Carte) {
	var flag int

	for j := range 4 {
		if j == cl.Pos {
			flag = HAS
		} else {
			flag = HNOT
		}
		if c.Exc {
			cl.Memo[j].Exc = flag
		} else if c.Atout {
			cl.Memo[j].Atout[c.Ind-1] = flag
		} else {
			cl.Memo[j].Colors[c.Color][c.Ind-1] = flag
		}
	}
}

/*
Add des cartes d'une "main" en tables Memo d'un joueur
*/
func MajMemoClient(cl *common.Client) {
	for i := range len(cl.Hand) {
		AddCarteMemos(cl, cl.Hand[i])
	}
}

/*
Add des cartes des "mains" des 4 joueurs en tables Memo
*/
func MajMemo(client *common.Client) {
	for cl, _ := range client.Groupe.Joueurs {
		//if cl.Auto {   ///M
		MajMemoClient(cl)
		//}  ///M
	}
}

/*
Add carte"Chien" en tables Memo
*/
func AddCarteMemosChien(cl *common.Client, preneur int, c common.Carte) {
	for j := range 4 {
		//#log.Println("MC1")
		if j != preneur {
			//#log.Println("MC2 ", cl.Pos, j, c)
			if c.Exc {
				//cl.Memo[j].Exc = false
				cl.Memo[j].Exc = HNOT
			} else if c.Atout {
				//cl.Memo[j].Atout[c.Ind-1] = false
				cl.Memo[j].Atout[c.Ind-1] = HNOT
			} else {
				//cl.Memo[j].Colors[c.Color][c.Ind-1] = false
				cl.Memo[j].Colors[c.Color][c.Ind-1] = HNOT
			}
		} else {
			//if j == preneur {
			//#log.Println("MC3")
			if c.Exc {
				//cl.Memo[j].Exc = true
				cl.Memo[j].Exc = HAS
			} else if c.Atout {
				//cl.Memo[j].Atout[c.Ind-1] = true
				cl.Memo[j].Atout[c.Ind-1] = HAS
			} else if c.Ind == 14 { // Roi ne peut être mis au Chien
				//cl.Memo[j].Colors[c.Color][c.Ind-1] = true
				cl.Memo[j].Colors[c.Color][c.Ind-1] = HAS
			}
			//}
		}
	}
}

/*
Add des cartes d'un "Chien" en tables Memo d'un joueur
*/
func MajMemosChienClient(cl *common.Client) {
	for i := range len(cl.Groupe.Chien) {
		preneur := common.FindPreneurByName(cl, cl.Groupe.NomPreneur)
		AddCarteMemosChien(cl, preneur, cl.Groupe.Chien[i])
	}
}

/*
Add des cartes des "Chiens" des 4 joueurs en tables Memo
*/
func MajMemosChien(client *common.Client) {
	for cl, _ := range client.Groupe.Joueurs {
		//if cl.Auto { ///M
		MajMemosChienClient(cl)
		//}  ///M
	}
}

/*
"Main" et "Chien" du preneur en table Memo
*/
func MajMemosPreneur(client *common.Client) {
	cl := common.FindClientByName(client, client.Groupe.NomPreneur)
	InitMemosClient(cl)
	MajMemoClient(cl)
	MajMemosChienClient(cl)
}

func AffMemosColor(cl *common.Client) {
	couleur := [4]string{"Coeur:   ", "Pique:   ", "Carreau: ", "Trefle:  "}
	for coul := range 4 {
		fmt.Printf("%s", couleur[coul])
		for m := range 4 {
			for c := range 14 {
				//fmt.Printf("%v", b2i[cl.Memo[m].Colors[coul][c]]) ///
				fmt.Printf("%d", cl.Memo[m].Colors[coul][c])
			}
			fmt.Printf("\t\t\t")
		}
		fmt.Printf("\n")
	}
}

/*
Affichage des tableaux Memo
*/
func AffMemos(client *common.Client) {
	for cl, _ := range client.Groupe.Joueurs {
		//if cl.Auto {   ///M
		fmt.Printf("Joueur %d - ", cl.Pos)
		AffHand(cl, cl.Pos) //
		fmt.Printf("Atouts:  ")
		for m := range 4 {
			//fmt.Printf("%v ", b2i[cl.Memo[m].Exc])
			fmt.Printf("%d ", cl.Memo[m].Exc)
			for a := range 21 {
				//fmt.Printf("%v", b2i[cl.Memo[m].Atout[a]])
				fmt.Printf("%d", cl.Memo[m].Atout[a])
			}
			fmt.Printf("    \t")
		}
		fmt.Printf("\n")
		AffMemosColor(cl)

		fmt.Printf("\n")

		//}   ////M
	}
}

/*
Tri des 4 "Mains"
*/
func TrierMains(client *common.Client) {
	for jr := range 4 {
		cl := common.FindClient(client, jr)
		cl.Hand = TrierCartes(cl.Hand)
	}
}

/*
Tri d'une "Main"
*/
func TrierCartes(handChien []common.Carte) []common.Carte {
	var ex, at, co, ca, pi, tr, hc []common.Carte

	for _, c := range handChien {
		if c.Exc {
			ex = append(ex, c)
		} else if c.Atout {
			at = append(at, c)
		} else {
			switch c.Color {
			case 0:
				co = append(co, c)
			case 1:
				ca = append(ca, c)
			case 2:
				pi = append(pi, c)
			case 3:
				tr = append(tr, c)
			}
		}
	}
	sort.Slice(at, func(i, j int) bool {
		return at[i].Ind < at[j].Ind
	})
	sort.Slice(co, func(i, j int) bool {
		return co[i].Ind < co[j].Ind
	})
	sort.Slice(ca, func(i, j int) bool {
		return ca[i].Ind < ca[j].Ind
	})
	sort.Slice(pi, func(i, j int) bool {
		return pi[i].Ind < pi[j].Ind
	})
	sort.Slice(tr, func(i, j int) bool {
		return tr[i].Ind < tr[j].Ind
	})

	hc = nil
	hc = append(hc, ex...)
	hc = append(hc, at...)
	hc = append(hc, co...)
	hc = append(hc, ca...)
	hc = append(hc, pi...)
	hc = append(hc, tr...)
	return hc
}

func raz_Hand_Chien_Plis(client *common.Client) {
	client.Groupe.Chien = nil
	for c := range client.Groupe.Joueurs {
		c.Hand = nil
	}
}

/*
Distribution des cartes
jd=donneur
*/
func Distribuer(client *common.Client, paquet common.Paquet, jd int) {
	index := 0
	i_Chien := 6

	//#log.Println("INIT MEMO")
	InitMemos(client)
	//AffMemos(client) ////P

	raz_Hand_Chien_Plis(client)
	cl := common.FindClient(client, jd)
	for index < 78 {
		alea := rand.Intn(4)

		if i_Chien > 0 && ((alea == 1 && index > 2) || (index > (77 - i_Chien*4))) {
			Add_carte_Chien_index(client, paquet, index)
			i_Chien--
			index++
		}

		Add_3_cartes(cl, paquet, jd, index)
		jd = Next_joueur(jd)
		cl = common.FindClient(client, jd)
		index += 3
	}

	// Trier mains
	TrierMains(client)
	client.Groupe.Chien = TrierCartes(client.Groupe.Chien)
	//#log.Println("FIN DISTRIBUER")
}
