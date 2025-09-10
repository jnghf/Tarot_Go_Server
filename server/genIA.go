package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"fmt"
	"log"
)

/*
Retourne longues inversé
*/
func RevLongues(l [4]carte.Longue) (res [4]carte.Longue) {
	res = l
	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}
	return res
}

/*
Couleur la plus forte dans un pli
*/
func IAMaxColorPli(cl *common.Client, tabColor []common.Carte) int {
	max := 0
	for _, c := range cl.Groupe.Pli {
		if c.Ind > max {
			max = c.Ind
		}
	}
	return max
}

/*
Couleur la plus forte dans un tableau
*/
func IACteSupColor(tabColor []common.Carte, ind int) common.Carte {
	for _, c := range tabColor {
		if c.Ind > ind {
			return c
		}
	}
	return tabColor[0]
}

/*
Génération d'un slice de la couleur demandée
*/
func IAColorDemandee(ctesValides []common.Carte, color int) []common.Carte {
	var colorDemand []common.Carte
	for _, c := range ctesValides {
		if c.Color == color {
			colorDemand = append(colorDemand, c)
		}
	}
	return colorDemand
}

/*
Surcoupe du Joueur possible
*/
func IASurcoupe(cl *common.Client, color, nPli, jr int) bool {
	jr = carte.Next_joueur(jr)
	for nPli < 3 {
		// si couleur vide et si atout
		// return true
		if IAColorVide(cl, color, jr) && !IAAtoutVide(cl, jr) {
			return true
		}
		jr = carte.Next_joueur(jr)
		nPli++

	}

	return false
}

/*
Carte couleur maître ?
*/
func IsCouleurMaitre(cl *common.Client, coul, ind int) bool {
	joueur := cl.Pos
	for i := ind; i < 14; i++ {
		for j := 0; j < 3; j++ {
			joueur = carte.Next_joueur(joueur)
			if cl.Memo[joueur].Colors[coul][i] != carte.HNOT { // UNK or HAS
				return false
			}
		}

	}
	return true
}

/*
Nb de couleurs maîtres dans main
*/
func NbCouleurMaitre(cl *common.Client, coul int) int {
	nb := 0
	for _, c := range cl.Hand {
		if !c.Atout && !c.Exc && c.Color == coul {
			if IsCouleurMaitre(cl, coul, c.Ind) {
				log.Println("Coul ", coul, " Ind: ", c.Ind)
				nb++
			}
		}
	}
	return nb
}

/*
Joueur n'a pas la couleur ?
*/
func IAColorVide(cl *common.Client, color, jr int) bool {
	for i := range 14 {
		if cl.Memo[jr].Colors[color][i] != carte.HNOT {
			return false
		}
	}
	return true
}

/*
Joueur n'a pas d'atouts ?
*/
func IAAtoutVide(cl *common.Client, jr int) bool {
	for i := range 21 {
		if cl.Memo[jr].Atout[i] != carte.HNOT {
			return false
		}
	}
	return true
}

/*
Couleur pleine dans main (avec une tolérance)
*/
func IsCouleurPleine(hand []common.Carte, coul int, tolerance int) bool {
	requiredRanks := []int{14, 13, 12, 11, 10, 9, 8, 7, 6} // R .. 7
	missing := 0

	for _, rank := range requiredRanks {
		found := false
		for _, card := range hand {
			if !card.Atout && !card.Exc && card.Color == coul && card.Ind == rank {
				found = true
				break
			}
		}
		if !found {
			missing++
			if missing > tolerance {
				return false
			}
		}
	}
	return true
}

/*
Nb de couleurs pleines dans main
*/
func NbCouleursPleines(hand []common.Carte, tolerance int) int {
	nb := 0
	for coul := range 4 {
		if IsCouleurPleine(hand, coul, tolerance) {
			nb++
		}
	}
	return nb
}

// Au moins minLongueur cartes dans la couleur (ex. : 5 ou 6+)
// Pas de Roi, ni Dame (parfois pas de Cavalier, selon la définition choisie)
func IsLongueCreuse(hand []common.Carte, couleur int, minLongueur int) bool {
	count := 0
	hasHead := false

	for _, card := range hand {
		if !card.Exc && !card.Atout && card.Color == couleur {
			count++
			if card.Ind == 14 || card.Ind == 13 { // R , D
				hasHead = true
				break
			}
		}
	}

	return count >= minLongueur && !hasHead
}

// Longueur ≥ minlength
// Têtes (Roi, Dame, Cavalier) ≥ minHeads
func IsCouleurForte(hand []common.Carte, couleur int, minLength int, minHeads int) bool {
	count := 0
	heads := 0

	for _, card := range hand {
		if !card.Exc && !card.Atout && card.Color == couleur {
			count++
			switch card.Ind {
			case 14, 13, 12: //  "R", "D", "C"
				heads++
			}
		}
	}

	return count >= minLength && heads >= minHeads
}

/*
Nb de couleurs fortes dans main
(longueur min et minimum de têtes)
*/
func NbCouleursFortes(hand []common.Carte, minLength int, minHeads int) int {
	nb := 0
	for coul := range 4 {
		if IsCouleurForte(hand, coul, minLength, minHeads) {
			nb++
		}
	}
	return nb
}

/*
Nb d'atouts dans la lain <= maxValue
*/
func NbFaiblesAtouts(hand []common.Carte, maxValue int) int {
	count := 0
	for _, card := range hand {
		if card.Atout && card.Ind <= maxValue {
			count++
		}
	}
	return count
}

/*
Poids par type d'atout
*/
func PoidsAtout(ind int) int {
	switch ind {
	case 21:
		return 10
	case 1:
		return 9
	case 20:
		return 8
	case 19:
		return 7
	case 18:
		return 6
	case 17:
		return 5
	case 16, 15, 14:
		return 3
	case 13, 12, 11, 10, 9, 8, 7:
		return 1
	case 6, 5, 4, 3, 2:
		return 0
	default:
		return 0
	}
}

/*
Poids couleur dans une main
*/
func PoidsCouleur(hand []common.Carte, couleur int) int {
	score := 0
	length := 0
	for _, card := range hand {
		if !card.Exc && !card.Atout {
			if card.Color != couleur {
				continue
			}
			length++
			switch card.Ind {
			case 14: // "R"
				score += 5
			case 13: // "D"
				score += 4
			case 12: //"C"
				score += 3
			case 11: //"V"
				score += 2
			case 10, 9, 8, 7:
				score += 1
			}
		}
	}
	switch {
	case length >= 6:
		score += 2
	case length == 5:
		score += 1
	case length == 3:
		score -= 1
	case length <= 2:
		score -= 2
	}
	return score
}

/*
Couleur faible dans main?
*/
func IsCouleurFaible(hand []common.Carte, couleur int) bool {
	score := 0
	length := 0
	hasRoi := false
	for _, card := range hand {
		if !card.Exc && !card.Atout {
			if card.Color != couleur {
				continue
			}
			length++
			switch card.Ind {
			case 14: // "R"
				score += 5
				hasRoi = true
			case 13: // "D"
				score += 4
			case 12: // "C"
				score += 3
			case 11: // "V"
				score += 2
			case 10, 9, 8, 7:
				score += 1
			}
		}
	}
	// On considère une couleur faible si :
	// - score faible (< 6),
	// - ou longueur courte (≤ 2),
	// - ou Roi sec (Roi mais longueur ≤ 2)
	if score < 6 || length <= 2 || (hasRoi && length <= 2) {
		return true
	}
	return false
}

/*
Y a t'il une carte supérieure à ind dans la couleur?
*/
func IsPlusCoulJoueur(cl *common.Client, coul, jr, ind int) bool {
	//plus:=ind
	for c := ind; c < 14; c++ {
		if cl.Memo[jr].Colors[coul][c] != carte.HNOT { // UNK ou HAS
			return true
		}
	}
	return false
}

/*
Un joueur a t'il une Couleur supérieure?
*/
func IsPlusCoulDefense(cl *common.Client, coul, ind int) bool {
	jr := cl.Pos

	for i := 0; i < 3; i++ {
		jr = carte.Next_joueur(jr)
		if IsPlusCoulJoueur(cl, coul, jr, ind) {
			return true
		}
	}
	return false
}

/*
Maximum possible d'une couleur pour un joueur
(Analyse Memo)
*/
func MaxCouleurJoueur(cl *common.Client, coul, jr int) int {
	maxCoul := 0
	//cl.Memo[joueur].Colors[coul][i]
	for c := range 14 {
		if cl.Memo[jr].Colors[coul][c] != carte.HNOT { // UNK ou HAS
			maxCoul++
		}
	}
	//log.Println(cl.Pos, jr, " MAXCOUL: ", maxCoul) ///
	return maxCoul
}

/*
Maximum possible d'une couleur pour la défense
*/
func MaxCouleurDefense(cl *common.Client, coul int) int {
	maxCouleur := 0
	jr := cl.Pos

	for i := 0; i < 3; i++ {
		jr = carte.Next_joueur(jr)
		max := MaxCouleurJoueur(cl, coul, jr)

		if max > maxCouleur {
			maxCouleur = max
		}
		//fmt.Print(cl.Pos, jr, " MAXCOULDEF: ", max, maxCouleur, " - ")
	}

	fmt.Println()
	return maxCouleur
}

/*
Max atouts possible pour un joueur
(Analyse Memo)
*/
func MaxAtoutsJoueur(cl *common.Client, jr int) int {
	maxAtouts := 0
	for _, c := range cl.Memo[jr].Atout {
		if c != carte.HNOT { // UNK ou HAS
			maxAtouts++
		}
	}
	//log.Println(cl.Pos,jr, " MAXATJR: ", maxAtouts)
	return maxAtouts
}

/*
Max atouts possible pour la Défense
*/
func MaxAtoutsDefense(cl *common.Client) int {
	maxAtouts := 0
	jr := cl.Pos

	for i := 0; i < 3; i++ {
		jr = carte.Next_joueur(jr)
		max := MaxAtoutsJoueur(cl, jr)

		if max > maxAtouts {
			maxAtouts = max
		}
		//fmt.Print(cl.Pos, jr, " MAXATJR: ", max, maxAtouts, " - ")

	}
	fmt.Println()
	return maxAtouts
}

/* Un atout puissant, c’est un atout haut dans la hiérarchie, qui a une forte valeur stratégique car il permet souvent de remporter les plis importants.
Dans le tarot, on considère généralement puissants :
Atout	Raison
21	L’atout le plus fort
Petit (1)	L’atout le plus fragile mais clé
20	Très fort
19, 18, 17	Hauts atouts souvent puissants
📊 Proposition d’évaluation pondérée des atouts :
Atout	Score
21	10
Petit (1)	9
20	8
19	7
18	6
17	5
16–14	3
13–7	1
6–2	0
*/

func AtoutPoids(rank int) int {
	switch rank {
	case 21:
		return 10
	case 1:
		return 9
	case 20:
		return 8
	case 19:
		return 7
	case 18:
		return 6
	case 17:
		return 5
	case 16, 15, 14:
		return 3
	case 13, 12, 11, 10, 9, 8, 7:
		return 1
	case 6, 5, 4, 3, 2:
		return 0
	default:
		return 0
	}
}

/*
Analyse main
*/
func AtoutsAnalyse(hand []common.Carte) (total int, strong int, weak int, hasPetit bool, hasExcuse bool, powerScore int) {
	for _, c := range hand {
		if c.Exc {
			total++
			hasExcuse = true
		}
		if c.Atout {
			total++
			if c.Ind == 1 {
				hasPetit = true
			}
			power := AtoutPoids(c.Ind)
			powerScore += power

			if power >= 6 {
				strong++
			} else if power > 0 {
				weak++
			}
		}
	}
	return
}
