package carte

import (
	"Tarot_Go_Server/common"
)

/*
 */
func Choix_possible(client *common.Client, entame, jr int, c common.Carte) (possible bool, msgError string) {
	var at_demande bool
	var col_demande, max int

	if jr == entame || c.Exc {
		return true, ""
	}
	if client.Groupe.Pli[entame].Exc {
		if jr == Next_joueur(entame) {
			return true, ""
		}
		at_demande = client.Groupe.Pli[Next_joueur(entame)].Atout
		col_demande = client.Groupe.Pli[Next_joueur(entame)].Color
	} else {
		at_demande = client.Groupe.Pli[entame].Atout  // booleen
		col_demande = client.Groupe.Pli[entame].Color // int
	}
	//#log.Println("entame: ", entame, " jr: ", jr, " c: ", c)
	//#log.Println("CARTE ENTAME: ", client.Groupe.Pli[Next_joueur(entame)])
	//#log.Println("Atout demandé:", at_demande, "Coul: ", col_demande, "Carte: ", c, max)
	if at_demande {
		//#log.Println("POSSIBLEATOUT")
		if hasAtout(client, jr) {
			max = Pli_max_atout(client, entame, jr)
			//#log.Println("REVOIR")
			if hasAtoutPlus(client, jr, max) {
				if c.Atout && c.Ind > max {
					return true, "" // atout supérieur au précédent du Pli
				} else {
					return false, "Il faut monter !" ///
				}
			} else if c.Atout {
				return true, "" // pas d'atout supérieur au précédent du Pli
			} else {
				return false, "Atout demandé !" // atout demandé et jeu couleur
			}

		} else {
			return true, "" // atout demandé et pas d'atout dans la main
		}
	} else { // couleur demandee
		//#log.Println("POSSIBLECOLOR: ", col_demande)
		if hasColor(client, jr, col_demande) {
			//log.Println("HASCOLOR ", jr, col_demande, c.Atout, c.Color)
			if !c.Atout && c.Color == col_demande {
				return true, "" // couleur correspondant à celle demandée
			} else {
				//#log.Println("couleur ne correspondant pas à celle demandée")
				return false, string_color[col_demande] + " demandé" // couleur ne correspondant pas à celle demandée
			}
		} else if hasAtout(client, jr) {
			max = Pli_max_atout(client, entame, jr)
			if hasAtoutPlus(client, jr, max) {
				if c.Atout && c.Ind > max {
					return true, "" // atout supérieur au précédent du pli
				} else { ////
					return false, "Il faut monter !" ///
				} ////
			} else if c.Atout {
				return true, "" // pas d'atout supérieur au précédent du pli
			}
		} else {
			return true, "" // pas de couleur demandee et pas d'atout
		}
	}

	return false, "Atout demandé" ///????
}
