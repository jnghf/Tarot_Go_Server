package carte

import (
	"Tarot_Go_Server/common"
	"fmt"
)

/*
Calcul des points du Preneur
(Plis Preneur + Chien si Garde ou SChien)
*/
func PointsPreneur(client *common.Client, Ench, preneur int) (points int) {
	points = 0
	cl := common.FindClient(client, preneur)
	for _, cte := range cl.Plis {
		points += cte.Val
	}
	if Ench == common.GARDE || Ench == common.SANSCHIEN {
		points += PointsChien(client)
	}
	return points / 2
}

/*
Calcul des points du Chien
*/
func PointsChien(client *common.Client) (pts int) {
	pts = 0
	for _, c := range client.Groupe.Chien {
		fmt.Println("PTCH ", c)
		pts += c.Val
	}
	fmt.Println("AFFCHIEN")
	AffChien(client)
	fmt.Printf("PTChien: %v  \n", pts)
	return pts
}

/*
Retourne le Gagnant du pli (0 .. 3)
*/
func GagnantPli(Pli [4]common.Carte, entame int) (g int) {
	var mc common.Carte
	var np int

	fmt.Println("ENTAME:", entame)

	if Pli[entame].Exc {
		np = 2
		g = Next_joueur(entame)
		mc = Pli[g]
	} else {
		np = 3
		g = entame
		mc = Pli[entame]
	}
	jr := Next_joueur(g)
	for j := 0; j < np; j++ {
		if mc.Atout {
			if Pli[jr].Atout && Pli[jr].Ind > mc.Ind {
				g = jr
				mc = Pli[jr]
			}
		} else {
			if Pli[jr].Atout || (mc.Color == Pli[jr].Color && Pli[jr].Ind > mc.Ind) {
				g = jr
				mc = Pli[jr]
			}
		}
		jr = Next_joueur(jr)
	}
	fmt.Println("G: ", g)
	return g
}

/*
Retourne le Joueur maître du pli (pli non complet)
*/
func MaitrePli(Pli [4]common.Carte, entame, iJr int) (g int) {
	var mc common.Carte
	var np int

	fmt.Println("ENTAME:", entame)

	if Pli[entame].Exc {
		np = 1
		g = Next_joueur(entame)
		mc = Pli[g]
	} else {
		np = 0
		g = entame
		mc = Pli[entame]
	}

	if iJr < 1 {
		if Pli[entame].Exc {
			return -1
		} else {
			return g
		}
	}

	jr := Next_joueur(g)
	for j := np; j < iJr; j++ {
		if !mc.Exc {
			if mc.Atout {
				if Pli[jr].Atout && Pli[jr].Ind > mc.Ind {
					g = jr
					mc = Pli[jr]
				}
			} else {
				if Pli[jr].Atout || (mc.Color == Pli[jr].Color && Pli[jr].Ind > mc.Ind) {
					g = jr
					mc = Pli[jr]
				}
			}
		}
		jr = Next_joueur(jr)
	}
	fmt.Println("G: ", g)
	return g
}

/*
Affichage des scores
*/
func AffPoints(client *common.Client) {
	fmt.Print("Totaux -  ")
	//for j := range 4 {
	for cl, _ := range client.Groupe.Joueurs {
		//fmt.Printf("%s : %d  ", StringPosit[j], Cjoueurs[j].Points)
		fmt.Printf("%s : %d  ", StringPosit[cl.Pos], cl.Points)
	}
	fmt.Println()
}

/*
Calcul des Gains de la Partie
suivant les Points, Enchère, Nb de Bouts
*/
func Marque(client *common.Client, Ench, preneur, partie int, pBout bool) {
	const BASE = 25
	var contrat, signe, oudlers_Preneur int

	pts_Preneur := PointsPreneur(client, Ench, preneur)
	oudlers_Preneur = nb_oudlers_preneur(client, Ench, preneur)
	//fmt.Println("PREN: ", preneur, oudlers_Preneur, pts_Preneur)
	switch oudlers_Preneur {
	case 0: // pas de bout
		contrat = 56
	case 1: // 1 bout
		contrat = 51
	case 2: // 2 bouts
		contrat = 41
	case 3: // 3 bouts
		contrat = 36
	}
	//fmt.Println("PtsPreneur: ", pts_Preneur) ///D
	pts := pts_Preneur - contrat
	//fmt.Println("Pts: ", pts) ///D
	if pts >= 0 {
		signe = 1
	} else {
		signe = -1
	}
	if pBout {
		pts += 10 * signe
	}
	fmt.Println("Pts: ", pts)                                                           ///D
	fmt.Printf("Enchère: %d - Nb Bouts : %d - ", Ench, oudlers_Preneur)                 //D
	fmt.Printf("Contrat: %d - Preneur : %d - Pts: %d\n", contrat, preneur, pts_Preneur) ///D
	switch Ench {
	case common.GARDE:
		pts = (BASE*signe + pts) * 2
	case common.SANSCHIEN:
		pts = (BASE*signe + pts) * 4
	case common.CONTRECHIEN:
		pts = (BASE*signe + pts) * 6
	}

	fmt.Println("Pts: ", pts) ///D
	fmt.Print("Gains - ")

	for cl, _ := range client.Groupe.Joueurs {
		if cl.Pos == preneur {
			fmt.Printf("PRENEUR:: %s: %d  ", StringPosit[cl.Pos], pts*3) ///D
			cl.Points += pts * 3

		} else {
			fmt.Printf("DEFENSEUR:: %s: %d  ", StringPosit[cl.Pos], -pts) ///D
			cl.Points -= pts
		}
		cl.Score = pts
	}
	//  Affichage des Résultats
	fmt.Println("\nPartie N°: ", partie+1)
	AffPlis(client)
	AffChien(client)
	AffPoints(client)
}
