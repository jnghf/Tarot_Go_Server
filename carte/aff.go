package carte

import (
	"Tarot_Go_Server/common"
	"fmt"
)

/* si at_col == true affichage couleur(symbole) ou atout(A) */

func AfficherCarte(c common.Carte, at_col bool) (sc string) {
	/* 	if c.Ind == 0 {
		return fmt.Sprintf(" ")
	} else */
	if c.Exc {
		return "EXC "
	} else if c.Atout {
		if c.Ind == 0 {
			return " "
		}
		if at_col {
			return fmt.Sprintf("%dA ", c.Ind)
		} else {
			return fmt.Sprintf("%d ", c.Ind)
		}
	} else {
		var col string
		if c.Ind == 0 {
			return " "
		}
		if at_col {
			switch c.Color {
			case COEUR:
				col = string(rune(0x2665))
			case CARREAU:
				col = string(rune(0x2666))
			case PIQUE:
				col = string(rune(0x2660))
			case TREFLE:
				col = string(rune(0x2663))
			}
		}
		switch c.Ind {
		case 11:
			return fmt.Sprintf("%s%s ", "V", col)
		case 12:
			return fmt.Sprintf("%s%s ", "C", col)
		case 13:
			return fmt.Sprintf("%s%s ", "D", col)
		case 14:
			return fmt.Sprintf("%s%s ", "R", col)
		default:
			return fmt.Sprintf("%d%s ", c.Ind, col)
		}
	}
	//return ""
}

func AffPaquet(p common.Paquet) {
	for _, c := range p {
		sc := AfficherCarte(c, true)
		fmt.Printf("%s", sc)
	}
	fmt.Println()
}

func AffHand(client *common.Client, j int) { ///D  j???
	fmt.Printf("%v:  ", StringPosit[j])
	for _, c := range client.Hand {
		sc := AfficherCarte(c, true)
		fmt.Printf("%s", sc)
	}
	fmt.Println()
}

func AffHands(client *common.Client) {
	fmt.Println("AFFHANDS ", client.Groupe.ID)
	for cl, _ := range client.Groupe.Joueurs {
		AffHand(cl, cl.Pos)
	}
	fmt.Println()
}

func AffChien(client *common.Client) {
	fmt.Printf("%s %d: ", "Chien", client.Groupe.ID)
	for _, c := range client.Groupe.Chien {
		sc := AfficherCarte(c, true)
		fmt.Printf("%s ", sc)
	}
	fmt.Printf("\n")
}

// func AffMemosColor(cl *common.Client) {
// 	couleur := [4]string{"Coeur:   ", "Pique:   ", "Carreau: ", "Trefle:  "}
// 	for coul := range 4 {
// 		fmt.Printf("%s", couleur[coul])
// 		for m := range 4 {
// 			for c := range 14 {
// 				//fmt.Printf("%v", b2i[cl.Memo[m].Colors[coul][c]]) ///
// 				fmt.Printf("%d", cl.Memo[m].Colors[coul][c])
// 			}
// 			fmt.Printf("\t\t\t")
// 		}
// 		fmt.Printf("\n")
// 	}
// }

// /*
// Affichage des tableaux Memo
// */
// func AffMemos(client *common.Client) {
// 	for cl, _ := range client.Groupe.Joueurs {
// 		//if cl.Auto {   ///M
// 		fmt.Printf("Joueur %d\n", cl.Pos)
// 		AffHand(cl, cl.Pos) //
// 		fmt.Printf("Atouts:  ")
// 		for m := range 4 {
// 			//fmt.Printf("%v ", b2i[cl.Memo[m].Exc])
// 			fmt.Printf("%d ", cl.Memo[m].Exc)
// 			for a := range 21 {
// 				//fmt.Printf("%v", b2i[cl.Memo[m].Atout[a]])
// 				fmt.Printf("%d", cl.Memo[m].Atout[a])
// 			}
// 			fmt.Printf("    \t")
// 		}
// 		fmt.Printf("\n")
// 		AffMemosColor(cl)

// 		fmt.Printf("\n")

// 		//}   ////M
// 	}
// }

/*
 */
func AffPli(client *common.Client, j int) {
	//fmt.Printf("Pli%v:  ", j)
	cl := common.FindClient(client, j)
	for _, c := range cl.Plis {
		sc := AfficherCarte(c, true)
		fmt.Printf("%s", sc)
	}
	fmt.Println()
}

/*
 */
func AffPlis(client *common.Client) {
	fmt.Printf("Plis:  %d\n", client.Groupe.ID)
	for j := 0; j < 4; j++ {
		cl := common.FindClient(client, j)
		fmt.Print(StringPosit[j], " : ")
		AffPli(cl, j)
	}
	fmt.Println()
}

/*
 */
func VisuPli(groupe *common.Groupe) {
	fmt.Print("PLI JEU: ")
	for _, c := range groupe.Pli {
		fmt.Printf("%s", AfficherCarte(c, true))
	}
	fmt.Println()
}
