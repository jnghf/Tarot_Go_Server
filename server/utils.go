package server

import (
	"Tarot_Go_Server/common"
)

/*
Recherche du Nom du Joueur à la position ipos
*/
func findName(client *common.Client, ipos int) (nameDonneur string) {
	for l, _ := range client.Groupe.Joueurs {
		if l.Pos == ipos {
			return l.Nom
		}
	}
	return ""
}
