package server

import (
	"Tarot_Go_Server/carte"
	"Tarot_Go_Server/common"
	"fmt"
	"log"
	"os"
	"time"
	//"log"
)

// struct PliPartie, Partie
type PliPartie struct {
	Ent     int
	Pli     [4]common.Carte
	Gagnant int
	Pts     int
}

var Poles = "NWSE"
var PlisPartie [18]PliPartie

/*
Création répertoire de sauvegarde des Parties
Création du Fichier de sauvegarde des Parties si
changement de jour
*/
func CreateFilePartie() {
	dirParties := "parties"

	// Créer le répertoire s'il n'existe pas
	err := os.MkdirAll("parties", os.ModePerm)
	if err != nil {
		fmt.Println("Erreur création répertoire:", err)
		return
	}

	filename := dirParties + "/parties" + time.Now().Format("20060102")

	// Création fichier partiesyyyymmdd s'il n'existe pas
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		if !os.IsExist(err) {
			fmt.Println("Erreur lors de la création du fichier :", err)
		}
	}

	defer file.Close()
}

/*
Ouverture du fichier de sauvegarde des Parties
du jour courant
*/
func OpenFilePartie() *os.File {
	nameFile := "parties/parties" + time.Now().Format("20060102")
	log.Println("NAMEFILE: ", nameFile)
	file, err := os.OpenFile(nameFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erreur d'ouverture:", err)

	}
	return file
}

/*
Affichage des Mains et du Chien dans un Fichier
Affichage Main et Chien du Preneur après un Ecart
*/
func AffMainsChienPartie(client *common.Client, apresEcart bool) {
	file := OpenFilePartie()

	if !apresEcart {
		fmt.Fprintln(file, "Avant Ecart")
		AffHandsPartie(file, client)
	} else {
		fmt.Fprintln(file, "Après Ecart")
		cl := common.FindClient(client, client.Groupe.Preneur)
		AffHandPartie(file, cl, cl.Pos)
	}

	AffChienPartie(file, client)

	defer file.Close()
}

/*
Affichage des Mains dans un Fichier
*/
func AffHandsPartie(file *os.File, client *common.Client) {
	for cl := range client.Groupe.Joueurs {
		AffHandPartie(file, cl, cl.Pos)
	}
}

/*
Affichage d'une Main
*/
func AffHandPartie(file *os.File, cl *common.Client, j int) {
	fmt.Fprintf(file, "%v:  ", carte.StringPosit[j])
	for _, c := range cl.Hand {
		sc := carte.AfficherCarte(c, true)
		fmt.Fprintf(file, "%s", sc)
	}
	fmt.Fprintln(file)
}

/*
Affichage du Chien
*/
func AffChienPartie(file *os.File, client *common.Client) {
	fmt.Fprintf(file, "%s %d: ", "Chien", client.Groupe.ID)
	for _, c := range client.Groupe.Chien {
		sc := carte.AfficherCarte(c, true)
		fmt.Fprintf(file, "%s ", sc)
	}
	fmt.Fprintf(file, "\n\n")
}

/*
Enregistrement d'un pli et entame
*/
func EnregPliPartie(cl *common.Client, pli [4]common.Carte, nPli, ent int) {
	PlisPartie[nPli].Pli = pli
	PlisPartie[nPli].Ent = ent
}

/*
Enregistrement du Gagnant du pli
*/
func EnregGagnantPli(nPli, gagnant int) {
	PlisPartie[nPli].Gagnant = gagnant
}

/*
Affichage du déroulement d'une Partie
*/
func AffPartie(partie, preneur int, ench string, score int) {
	file := OpenFilePartie()
	log.Println("AFFPARTIE: ", file)

	fmt.Fprintln(file, "Partie N°: ", partie+1)
	fmt.Fprintln(file, "Preneur: ", string(Poles[preneur]), "   Enchère: ", ench)

	fmt.Fprintln(file, "N\t", "W\t", "S\t", "E\t", "N\t", "W\t", "S\t", "Pts Preneur")

	for p := 0; p < 18; p++ {
		ent := PlisPartie[p].Ent
		AffLignePartie(file, preneur, p, ent)
	}
	fmt.Fprintln(file, "\nScore:  ", score)
	fmt.Fprintln(file)
	fmt.Fprintln(file, "--------------------------------------------------------------------")

	defer file.Close()
}

/*
Affichage d'un Coup d'une Partie
*/
func AffLignePartie(file *os.File, preneur, p, ent int) {
	var i int

	//	Décalage jusqu'à entame
	for i = 0; i < ent; i++ {
		fmt.Fprint(file, "\t")
	}
	//	Affichage des 4 cartes jouées
	for c := 0; c < 4; c++ {
		fmt.Fprint(file, carte.AfficherCarte(PlisPartie[p].Pli[ent], true), "\t")
		ent = carte.Next_joueur(ent)
		i++
	}
	//	Décalage jusqu'au champ Points
	for i < 7 {
		fmt.Fprint(file, "\t")
		i++
	}
	//	Affichage des points du Preneur si gagnant
	if preneur == PlisPartie[p].Gagnant {
		fmt.Fprint(file, PointsPli(p), "\n") //  points pli Preneur
	} else {
		fmt.Fprintln(file)
	}

}

/*
Calcul des Points du Pli
*/
func PointsPli(p int) int {
	var pts int

	for i := range 4 {
		if !PlisPartie[p].Pli[i].Exc {
			pts += PlisPartie[p].Pli[i].Val
		}
	}
	return pts / 2
}
