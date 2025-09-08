package carte

import (
	"Tarot_Go_Server/common"

	"sort"
)

type Longue struct {
	Couleur    int
	Nb         int
	Nb_honneur int
	Cte        []common.Carte
	Roi        bool
	Dame       bool
	Cavale     bool
	Valet      bool
}

/*
Création du tableau d'une couleur
Analyse des couleurs dans main + chien
*/
func Longue_color(hand []common.Carte, color int) (l Longue) {
	l.Nb = 0
	l.Nb_honneur = 0
	l.Couleur = color
	for _, c := range hand {
		if !c.Exc && !c.Atout && c.Color == color {
			l.Nb++
			l.Cte = append(l.Cte, c)
			switch c.Ind {
			case 14:
				l.Roi = true
				l.Nb_honneur++
			case 13:
				l.Dame = true
				l.Nb_honneur++
			case 12:
				l.Cavale = true
				l.Nb_honneur++
			case 11:
				l.Valet = true
				l.Nb_honneur++
			}
		}
	}

	return l
}

/*
Création du tableau des 4 couleurs
Les couleurs sont mémorisées dans un tableau de 4 élémentsq
Le tableau est trié dans l'ordre de Nb cartes puis de Nb Honneurs
Chaque couleur est triée dans l'ordre ascendant (1 -> R)
*/
func Longues_color(hand []common.Carte) (l [4]Longue) {
	// for col := 0; col < 4; col++ {
	for col := range 4 {
		l[col] = Longue_color(hand, col)

	}
	// trier longue par Nb puis Nb_honneur
	sort.Slice(l[:], func(i, j int) bool { // [:] array
		if l[i].Nb == l[j].Nb {
			return l[i].Nb_honneur < l[j].Nb_honneur
		}
		return l[i].Nb < l[j].Nb
	})

	return l
}
