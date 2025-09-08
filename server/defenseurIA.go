package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"log"
)

/*
*		IA Defenseurs
 */
func IADefenseur(client, cl *common.Client, entame, jr, iJr int) (cte common.Carte) {

	// Dernier pli
	if len(cl.Hand) == 1 {
		return cl.Hand[0]
	}

	if jr == entame { // 1er coup du pli
		cte = IAEntDefenseur(client, cl, entame, jr)
	} else {
		cte = IAJeuDefenseur(client, cl, entame, jr, iJr)
	}
	return cte
}

/*
Entame des Défenseurs
*/
func IAEntDefenseur(client, cl *common.Client, entame, jr int) (cte common.Carte) {

	// total, forts, faibles, petit, excuse, score :=
	total, _, _, petit, _, _ := AtoutsAnalyse(cl.Hand)
	longues := carte.Longues_color(cl.Hand)

	if !petit {

		if cl.Memo[cl.Groupe.Preneur].Atout[0] != carte.HAS && cl.Memo[jr].Atout[0] != carte.HNOT {
			if IAAtoutsMaitres(cl) > 0 {
				return IAFindMaxAtout(cl)
			} else {
				// Atout Medium ????
				return cl.Hand[total/2]
			}

		} else {

			for _, l := range RevLongues(longues) {
				if len(l.Cte) > 0 {
					return l.Cte[0]
				}
			}
		}

	} else {
		// Si Petit: jouer plus petite longue
		for _, l := range RevLongues(longues) {
			if len(l.Cte) > 0 {
				return l.Cte[0]
			}
		}
	}

	// A développer
	//
	log.Println("ALEA_DE01")
	return CarteAlea(cl, entame, jr) /// pour test
}

/*
joueurApresPreneur dit si un joueur est situé après le preneur
en partant de l'entame (ordre circulaire).
*/
func joueurApresPreneur(preneur, entame, joueur int) bool {
	for i := 1; i < 4; i++ { // on regarde les 3 joueurs suivants
		pos := (entame + i) % 4
		if pos == joueur {
			// Si on rencontre "joueur", mais pas encore "preneur" -> il est avant le preneur
			return false
		}
		if pos == preneur {
			// Le prochain qu’on rencontrera sera après le preneur
			for j := 1; j < 4; j++ {
				pos2 := (pos + j) % 4
				if pos2 == joueur {
					return true
				}
			}
			return false
		}
	}
	return false
}

/*
	Jeu (non entame des Défenseurs)
*/

func IAJeuDefenseur(client, cl *common.Client, entame, jr, iJr int) (cte common.Carte) {
	// total, forts, faibles, petit, excuse, score :=
	total, _, _, petit, excuse, _ := AtoutsAnalyse(cl.Hand)
	ctesValides := IACartesValides(cl, entame, jr)
	cteEnt := cl.Groupe.Pli[entame]
	longues := carte.Longues_color(cl.Hand)
	preneur := cl.Groupe.Preneur
	mp := carte.MaitrePli(cl.Groupe.Pli, entame, iJr)

	if len(ctesValides) < 2 {
		return ctesValides[0]
	}

	if cteEnt.Atout { //  Atout demandé
		mp := carte.MaitrePli(cl.Groupe.Pli, entame, iJr)
		if petit && total < 7 {
			if joueurApresPreneur(preneur, entame, jr) && mp != preneur && ctesValides[0].Ind == 1 {
				return ctesValides[0]
			} else {
				//return ctesValides[len(ctesValides)-1]
				return ctesValides[1]
			}

		}

		if total == 0 { // pas d'atouts
			// Defausse si joueur après preneur && maitre pli n'est pas le preneur
			if joueurApresPreneur(preneur, entame, jr) && mp != preneur {
				// Jouer plus grand longue
				for _, l := range RevLongues(longues) {
					if len(l.Cte) > 0 {
						return l.Cte[len(l.Cte)-1]
					}
				}
			} else {
				// Jouer plus petite longue
				for _, l := range longues {
					if len(l.Cte) > 0 {
						return l.Cte[0]
					}
				}
			}

		} else {
			// atout demandé et atout présent dans la main
			if iJr == 1 && joueurApresPreneur(preneur, entame, jr) {
				return ctesValides[len(ctesValides)-1]
			} else {
				return ctesValides[0]
			}
		}

	} else if cteEnt.Exc { // Exc demandée

		if iJr == 1 {
			return IAEntDefenseur(client, cl, entame, jr)
		} else {
			// Jouer plus petite longue
			for _, l := range longues {
				if len(l.Cte) > 0 {
					return l.Cte[0]
				}
			}
		}

	} else { //  Couleur demandée

		colorDemandee := IAColorDemandee(ctesValides, cteEnt.Color)
		maxColor := IAMaxColorPli(cl, colorDemandee) // indice maximum de la couleur

		if !excuse { // pas d'Excuse en main

			if len(colorDemandee) == 0 { // Coupe ou Défausse

				if ctesValides[0].Atout { // atout en main

					if joueurApresPreneur(preneur, entame, jr) {
						if mp == preneur {
							if cl.Groupe.Pli[preneur].Atout {
								if ctesValides[0].Ind == 1 {
									return ctesValides[1]
								} else {
									return ctesValides[0]
								}
							} else {
								return ctesValides[0]
							}
						} else {
							return ctesValides[0]
						}
					} else {
						//  si preneur surcoupe  &&  joueur a Petit
						if IAColorVide(cl, cteEnt.Color, preneur) && !IAAtoutVide(cl, preneur) && ctesValides[0].Ind == 1 {
							return ctesValides[1]
						} else {
							return ctesValides[0]
						}
					}

				} else { // pas couleur et pas d'atout
					if joueurApresPreneur(preneur, entame, jr) && mp != preneur {
						// carte points max hand
						l := RevLongues(longues)
						for i := 0; i < 4; i++ {
							if l[i].Nb > 0 {
								return l[i].Cte[len(l[i].Cte)-1]
							}
						}
					} else {
						// carte points min hand
						for i := 0; i < 4; i++ {
							if longues[i].Nb > 0 {
								return longues[i].Cte[0]
							}
						}
					}
				}

			} else { // Couleur demandée dans la main

				if joueurApresPreneur(preneur, entame, jr) {
					if mp == preneur {
						if cl.Groupe.Pli[preneur].Atout {
							if ctesValides[0].Ind == 1 {
								return ctesValides[1]
							} else {
								return ctesValides[0]
							}
						} else {
							if colorDemandee[len(colorDemandee)-1].Ind > cl.Groupe.Pli[preneur].Ind {
								return ctesValides[len(ctesValides)-1]
							} else {
								return ctesValides[0]
							}
						}
					} else {
						return ctesValides[len(ctesValides)-1]
					}

				} else {

					if IAColorVide(cl, cteEnt.Color, preneur) {
						return ctesValides[0]
					} else {
						return IACteSupColor(colorDemandee, maxColor)
					}
				}

			}
		} else { // Excuse en main

			if len(colorDemandee) == 0 { // Coupe ou Défausse

				if ctesValides[1].Atout { // atout en main
					if joueurApresPreneur(preneur, entame, jr) {
						if mp == preneur {
							if cl.Groupe.Pli[preneur].Atout {
								if ctesValides[1].Ind == 1 {
									return ctesValides[0]
								} else {
									return ctesValides[1]
								}
							} else {
								return ctesValides[1]
							}
						} else {
							return ctesValides[1]
						}
					} else {
						//  si preneur surcoupe  &&  joueur a Petit
						if IAColorVide(cl, cteEnt.Color, preneur) && !IAAtoutVide(cl, preneur) && ctesValides[1].Ind == 1 {
							return ctesValides[0]
						} else {
							return ctesValides[1]
						}
					}

				} else { // pas couleur et pas d'atout
					if joueurApresPreneur(preneur, entame, jr) && mp != preneur {
						// carte points max hand
						l := RevLongues(longues)
						for i := 0; i < 4; i++ {
							if l[i].Nb > 0 {
								return l[i].Cte[len(l[i].Cte)-1]
							}
						}
					} else {
						return ctesValides[0] // Exc
					}
				}

			} else { // Couleur demandée dans la main

				if joueurApresPreneur(preneur, entame, jr) && len(ctesValides) > 1 {
					if mp == preneur {
						if cl.Groupe.Pli[preneur].Atout {
							return ctesValides[0]
						} else {
							if colorDemandee[len(colorDemandee)-1].Ind > maxColor {
								return ctesValides[len(ctesValides)-1]
							} else {
								return ctesValides[1]
							}
						}
					} else {
						return ctesValides[len(ctesValides)-1]
					}

				} else {

					if IAColorVide(cl, cteEnt.Color, preneur) {
						return ctesValides[1]
					} else {
						return IACteSupColor(colorDemandee, maxColor)
					}
				}
			}

		}

	}

	log.Println("ALEA_DJ01: ", cteEnt, " @ ", cl.Hand)
	return CarteAlea(cl, entame, jr) /// pour test
}
