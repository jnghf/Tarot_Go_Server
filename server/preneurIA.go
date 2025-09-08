package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"log"
)

/*
*		IA du Preneur
 */
func IAPreneur(client, cl *common.Client, entame, nPli, jr, iJr int) (cte common.Carte) {
	carte.AffMemos(cl)

	//	dernier pli
	if len(cl.Hand) == 1 {
		return cl.Hand[0]
	}

	if jr == entame { // 1er coup du pli
		cte = IAEntPreneur(cl, entame, nPli, jr)
	} else {
		cte = IAJeuPreneur(cl, entame, nPli, jr, iJr)
	}
	return cte
}

/*
Entame du Preneur
*/
func IAEntPreneur(cl *common.Client, entame, nPli, jr int) (cte common.Carte) {

	j := cl.Pos
	jn := carte.Next_joueur(j)

	// Chasse si possible
	if cl.Memo[j].Atout[0] != carte.HAS && cl.Memo[jn].Atout[0] != carte.HNOT {
		// Non detenteur du Petit et Petit non joué
		cte, ch := IAChasse(cl, entame, jr)
		if ch {
			return cte
		}
	}

	// si preneur a Petit
	if cl.Memo[j].Atout[0] == carte.HAS {
		nbAt := NbAtouts(cl)
		switch {
		case nbAt > 9:
			return IAEntPetitLong(cl, entame, nPli, jr)
		case nbAt == 7 || nbAt == 8:
			return IAEntPetitMedium(cl, entame, nPli, jr)
		case nbAt <= 6:
			return IAEntPetitCourt(cl, entame, nPli, jr)

		}
	}

	total, forts, _, _, _, _ := AtoutsAnalyse(cl.Hand)
	longues := carte.Longues_color(cl.Hand)

	// Nombreux atouts et forts
	// Jeu longue petit si Couleurs Defense > Couleurs Maitres
	if total > 10 && forts > 2 { // a adapter
		if len(longues[3].Cte) > 0 && MaxCouleurDefense(cl, longues[3].Couleur) >
			NbCouleurMaitre(cl, longues[3].Couleur) {
			return longues[3].Cte[0]
		}
	}

	maxAtoutsDef := MaxAtoutsDefense(cl)

	// jeu cartes couleurs maitres si plus atouts Defense
	if maxAtoutsDef == 0 {
		for _, l := range RevLongues(longues) {
			if len(l.Cte) > 0 {
				for i := len(cl.Hand) - 1; i >= 0; i-- {
					if !cl.Hand[i].Atout && !cl.Hand[i].Exc && cl.Hand[i].Color == l.Couleur {
						if IsCouleurMaitre(cl, l.Couleur, cl.Hand[i].Ind) {
							return cl.Hand[i]
						}
					}
				}
			}
		}
	}

	// si Atouts Defense < AtoutsMaitre  jeu Atouts Maîtres
	if maxAtoutsDef != 0 && maxAtoutsDef < IAAtoutsMaitres(cl) {
		return IAFindMaxAtout(cl)

	} else {
		// jeu petite couleur si coupée par un joueur
		for coul := range 4 {
			for _, c := range cl.Hand {
				if !c.Atout && !c.Exc && c.Color == coul {
					joueur := cl.Pos
					for jr := 0; jr < 3; jr++ {
						joueur = carte.Next_joueur(joueur)
						if MaxCouleurJoueur(cl, coul, joueur) == 0 {
							return c
						}
					}
				}
			}
		}
	}

	for _, l := range RevLongues(longues) {
		if len(l.Cte) > 0 {
			for c := len(l.Cte) - 1; c >= 0; c-- {
				if IsPlusCoulDefense(cl, l.Couleur, l.Cte[c].Ind) {
					continue
				} else {
					return l.Cte[c]
				}
			}
		}
	}

	/// a etudier
	log.Println("ALEA_EP01: ", cl.Hand)
	return CarteAlea(cl, entame, jr) /// pour test -- provisoire
}

/*
*		Entame si Petit Long
 */
func IAEntPetitLong(cl *common.Client, entame, nPli, jr int) (cte common.Carte) {
	longues := carte.Longues_color(cl.Hand)
	// total, forts, faibles, petit, excuse, score :=
	total, _, faibles, _, _, _ := AtoutsAnalyse(cl.Hand)
	//
	if NbCouleursPleines(cl.Hand, 3) > 0 || NbCouleursFortes(cl.Hand, 5, 2) > 0 {
		return cl.Hand[total/2]
	}

	for _, l := range RevLongues(longues) {
		if len(l.Cte) > 0 && (IsCouleurFaible(l.Cte, l.Couleur) || IsLongueCreuse(l.Cte, l.Couleur, 5)) {
			return l.Cte[0]
		}
	}

	if faibles > 7 {
		return cl.Hand[total/2]
	}

	return IASaufPetit(cl, entame, jr)
}

/*
*		Ne pas jouer le Petit
 */
func IASaufPetit(cl *common.Client, entame, jr int) (cte common.Carte) {
	cte = CarteAlea(cl, entame, jr) /// pour test -- provisoire
	if cl.Hand[0].Atout && cl.Hand[0].Ind == 1 && cte.Atout && cte.Ind == 1 {
		return cl.Hand[1]
	}
	if cl.Hand[1].Atout && cl.Hand[1].Ind == 1 && cte.Atout && cte.Ind == 1 {
		return cl.Hand[0]
	}
	return
}

/*
*		Entame si Petit Medium
 */
func IAEntPetitMedium(cl *common.Client, entame, nPli, jr int) (cte common.Carte) {
	maxAtDef := MaxAtoutsDefense(cl)
	// total, forts, faibles, petit, excuse, score
	total, forts, faibles, _, _, _ := AtoutsAnalyse(cl.Hand)
	longues := carte.Longues_color(cl.Hand)

	if maxAtDef == 0 { // Si Defense n'a plus d'atout - Jeu couleur pleine
		for _, l := range RevLongues(longues) {
			if len(l.Cte) > 0 && IsCouleurPleine(l.Cte, l.Couleur, 4) {
				return l.Cte[0]
			}
		}
	}
	// si >+- atouts et couleur pleine  -->  jeu atout
	if total > 6 && NbCouleursPleines(cl.Hand, 4) > 0 {
		// Atout Medium
		return cl.Hand[total/2]
	}

	// si atouts faibles -->  jeu longue (R si possible)
	// A améliorer - voir si Défense coupe la couleur de la Longue ////
	if (total - faibles) > 1 {
		if len(longues[0].Cte) > 0 {
			if longues[0].Cte[len(longues[0].Cte)-1].Ind == 14 {
				return longues[0].Cte[len(longues[0].Cte)-1]
			} else {
				return longues[0].Cte[0]
			}
		}
	}

	// si atouts puissants  -->  jeu couleur faible
	if forts > 3 {
		for _, l := range RevLongues(longues) {
			if len(l.Cte) > 0 && IsCouleurFaible(l.Cte, l.Couleur) {
				return l.Cte[0]
			}
		}
	}

	return IASaufPetit(cl, entame, jr)
}

/*
*		Entame si Petit Court
 */
func IAEntPetitCourt(cl *common.Client, entame, nPli, jr int) (cte common.Carte) {
	longues := carte.Longues_color(cl.Hand)
	// recherche dans les longues
	// la plus longue d'abord
	for _, l := range RevLongues(longues) {
		// Carte la plus forte de la longue non maître
		if len(l.Cte) > 0 && !IsCouleurMaitre(cl, l.Couleur, l.Cte[len(l.Cte)-1].Ind) { // carte la plus forte
			return l.Cte[0]
		}
	}

	if len(longues[0].Cte) > 0 {
		return longues[0].Cte[0]
	}

	return IASaufPetit(cl, entame, jr)
}

/*
*		Chasse Petit
 */
func IAChasse(cl *common.Client, entame, jr int) (cte common.Carte, ch bool) {

	IAStartStopChasse(cl)

	if cl.Chasse {
		return IAFindMaxAtout(cl), true
	} else {
		nbAt := carte.NbAtoutsExc(cl, cl.Hand)
		if nbAt > 8 { // à adapter
			// Atout Medium
			return cl.Hand[nbAt/2], true
		}
		return cte, false // Pas de chasse
	}
}

/*
*	Non entame Preneur
 */
func IAJeuPreneur(cl *common.Client, entame, nPli, jr, iJr int) (cte common.Carte) {
	ctesValides := IACartesValides(cl, entame, jr)
	pts := IAPointsPli(cl)
	cteEnt := cl.Groupe.Pli[entame]
	colorDemandee := IAColorDemandee(ctesValides, cteEnt.Color)
	// total, forts, faibles, petit, excuse, score :=
	total, _, _, _, excuse, _ := AtoutsAnalyse(cl.Hand)

	if len(ctesValides) < 2 {
		return ctesValides[0]
	}

	// si première carte == Exc
	// Entame = carte 2eme joueur

	if cteEnt.Exc {
		if iJr == 1 {
			return IAEntPreneur(cl, entame, nPli, jr)
		} else {
			cteEnt = cl.Groupe.Pli[carte.Next_joueur(entame)]
		}
	}

	// si Entame == Atout
	//
	if cteEnt.Atout {

		if cteEnt.Ind == 21 && ctesValides[0].Exc {
			// Défausse Excuse
			return ctesValides[0]
		}

		// si Entame == Atout et si le joueur détient Atout
		if total > 0 {

			if excuse {
				if ctesValides[1].Ind != 1 { //Excuse et non Petit -> 1ère valide
					return ctesValides[1]
				} else { // Excuse et Petit -> Excuse
					return ctesValides[0]
				}

			} else {
				if ctesValides[0].Ind != 1 {
					return ctesValides[0]
				} else {
					return ctesValides[1]
				}
			}

		} else {
			// Atout demandé : pas d'atout
			// Jeu d'une carte de moindre valeur
			// en priorité dans une longue la plus courte

			lc := carte.Longues_color(ctesValides)
			min := 10
			for _, c := range lc {
				if c.Nb > 0 && c.Cte[0].Val < min {
					min = c.Cte[0].Val
					cte = c.Cte[0]
				}
			}
			return cte
		}

	} else {
		// si entame == couleur

		if excuse {

			if len(colorDemandee) > 0 && colorDemandee[len(colorDemandee)-1].Ind == 14 { // Si Roi
				return colorDemandee[len(colorDemandee)-1]
			}

			if pts > 5 {
				//// si !IASurcoupe
				if !IASurcoupe(cl, cteEnt.Color, nPli, jr) {
					return ctesValides[1]
				} else {
					return ctesValides[0] // Excuse
				}
			} else {
				return ctesValides[0] // Excuse
			}
		}

		if ctesValides[0].Atout { // si Entame == Couleur  et si le joueur coupe

			// si le joueur détient le Petit
			if ctesValides[0].Ind == 1 {
				if (total > 9 || total > (MaxAtoutsDefense(cl)/3)) && len(ctesValides) > 1 { ///?
					return ctesValides[1]
				} else {
					if !IASurcoupe(cl, cteEnt.Color, nPli, jr) {
						return ctesValides[0]
					} else {

						return ctesValides[1]
					}
				}

			} else {
				atMaitres := IAAtoutsMaitres(cl)
				if pts > 7 && atMaitres > 0 && iJr != 3 {
					// plus gros Atout détenu
					return ctesValides[len(ctesValides)-1]
				} else {
					// plus petit atout détenu
					return ctesValides[0]
				}
			}

		} else {
			// Entame = Couleur et pas d'atout
			/// carte couleur sup
			colorDemandee := IAColorDemandee(ctesValides, cteEnt.Color)
			if len(colorDemandee) > 0 {

				/// si coupé précédemment --> petit couleur
				mp := carte.MaitrePli(cl.Groupe.Pli, entame, iJr)
				if cl.Groupe.Pli[mp].Atout {
					return colorDemandee[0]
				}

				maxColor := IAMaxColorPli(cl, colorDemandee) // indice maximum de la couleur
				if iJr == 3 {
					// Dernier joueur du pli - Jeu carte prenante
					return IACteSupColor(colorDemandee, maxColor) /////
				} else {

					// A Revoir
					if pts > 5 { // A adapter
						return colorDemandee[len(colorDemandee)-1]
					} else {
						return IACteSupColor(colorDemandee, maxColor)
					}
				}

			} else {
				// Entame = Couleur - Pas d'atout et pas couleur demandee
				// Jeu plus petite carte dans Longues
				lc := carte.Longues_color(ctesValides)

				min := 10
				for _, c := range RevLongues(lc) {
					if c.Nb > 0 && c.Cte[0].Val < min {
						min = c.Cte[0].Val
						cte = c.Cte[0]
					}
				}
				return cte

			}
		}
	}

}
