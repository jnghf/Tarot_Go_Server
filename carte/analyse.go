package carte

import (
	"Tarot_Go_Server/common"
)

// func nb_oudlers(jr int) (nb int) {
// 	nb = 0
// 	for i := 0; i < 18; i++ {
// 		if Cjoueurs[jr].hand[i].Exc || (joueurs[jr].hand[i].Atout && (joueurs[jr].hand[i].Ind == 1 || joueurs[jr].hand[i].Ind == 21)) {
// 			nb++
// 		}
// 	}
// 	return nb
// }

func atout_exc_roi(c common.Carte) (ecart_poss bool) {
	if c.Atout || c.Exc || (!c.Atout && c.Ind == 14) {
		return true
	} else {
		return false
	}
}

func nb_oudlers_preneur(client *common.Client, ench, preneur int) (nb int) {
	nb = 0
	cl := common.FindClient(client, preneur)
	for _, c := range cl.Plis {
		if c.Bout {
			nb++
		}
	}
	if ench != common.CONTRECHIEN {
		for _, c := range client.Groupe.Chien {
			if c.Bout {
				nb++
			}
		}
	}
	return nb
}

func hasAtout(client *common.Client, jr int) bool {
	cl := common.FindClient(client, jr)
	for _, cte := range cl.Hand {
		if cte.Atout {
			return true
		}
	}
	return false
}

func hasAtoutPlus(client *common.Client, jr, max int) bool {
	cl := common.FindClient(client, jr)
	for _, cte := range cl.Hand {
		if cte.Atout && cte.Ind > max {
			return true
		}
	}
	return false
}

func hasColor(client *common.Client, jr, col int) bool {
	cl := common.FindClient(client, jr)
	for _, cte := range cl.Hand {
		if !cte.Exc && !cte.Atout && cte.Color == col {
			//log.Println("hasColor:", jr, col)
			return true
		}
	}
	return false
}

func Joueur_has_color(cl *common.Client, jr int, col_demande int) bool {
	for i := range 14 {
		if cl.Memo[jr].Colors[col_demande][i] == HAS {
			return true
		}
	}
	return false
}

func Joueur_has_atout(cl *common.Client, jr int) (has bool) {
	for i := range 21 {
		if cl.Memo[jr].Atout[i] == HAS {
			return true
		}
	}
	return false
}

func Pli_max_atout(client *common.Client, entame, jr int) (max int) {
	j := entame
	max = 0
	for {
		if client.Groupe.Pli[j].Atout && client.Groupe.Pli[j].Ind > max {
			max = client.Groupe.Pli[j].Ind
		}
		if j == jr {
			break
		}
		j = Next_joueur(j)
	}
	return max
}
