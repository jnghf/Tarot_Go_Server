package carte

import (
	"Tarot_Go_Server/common"
	"fmt"
)

type Cte struct {
	atout   string
	coeur   string
	carreau string
	pique   string
	trefle  string
}

/*
 */
func Aff_plateau_Pli(client *common.Client) {
	var Pli_jr [4]string
	for j := range 4 {
		Pli_jr[j] = AfficherCarte(client.Groupe.Pli[j], false)
	}
}

/*
 */
func RazPli(client *common.Client) {
	for j := range 4 {
		client.Groupe.Pli[j] = common.Carte{Exc: false, Atout: false, Bout: false, Color: 0, Ind: 0, Val: 0}
	}
}

/*  */
func RazPlis(client *common.Client) {
	for cl := range client.Groupe.Joueurs {
		cl.Plis = nil
	}
}

/*  */
func Aff_plateau(client *common.Client) {
	var hand_jr [4]Cte
	var pli_jr [4]string

	for j := range 4 {
		for _, c := range client.Hand {
			if c.Exc || c.Atout {
				hand_jr[j].atout += AfficherCarte(c, false)
			} else {
				switch c.Color {
				case COEUR:
					hand_jr[j].coeur += AfficherCarte(c, false)
				case CARREAU:
					hand_jr[j].carreau += AfficherCarte(c, false)
				case PIQUE:
					hand_jr[j].pique += AfficherCarte(c, false)
				case TREFLE:
					hand_jr[j].trefle += AfficherCarte(c, false)
				}
			}
		}
	}
	// cartes du Pli
	for j := range 4 {
		pli_jr[j] = AfficherCarte(client.Groupe.Pli[j], true)
	}
	Print_plateau(hand_jr, pli_jr)
}

/*
 */
func Print_plateau(h [4]Cte, pl [4]string) {

	fmt.Printf("%-40sA: %s\n", "", h[NORTH].atout)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2665)), h[NORTH].coeur)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2666)), h[NORTH].carreau)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2660)), h[NORTH].pique)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2663)), h[NORTH].trefle)
	fmt.Printf("%-40s%s\n", "", "________________")
	fmt.Printf("%-39s|       %4s     |\n", "", pl[NORTH])
	fmt.Printf("A: %-36s%-25sA: %s\n", h[WEST].atout, "|                |", h[EAST].atout)
	fmt.Printf("%s: %-36s%-25s%s: %s\n", string(rune(0x2665)), h[WEST].coeur, "|                |",
		string(rune(0x2665)), h[EAST].coeur)
	fmt.Printf("%s: %-36s%s%4s%s%4s%-8s%s: %s\n", string(rune(0x2666)), h[WEST].carreau, "| ",
		pl[WEST], "       ", pl[EAST], "|", string(rune(0x2666)), h[EAST].carreau)
	fmt.Printf("%s: %-36s%-25s%s: %s\n", string(rune(0x2660)), h[WEST].pique, "|                |",
		string(rune(0x2660)), h[EAST].pique)
	fmt.Printf("%s: %-36s%-5s%4s%-13s%s: %s\n", string(rune(0x2663)), h[WEST].trefle, "|       ",
		pl[SOUTH], "     |", string(rune(0x2663)), h[EAST].trefle)
	fmt.Printf("%-39s%s\n", "", "|________________|")
	fmt.Printf("%-40sA: %s\n", "", h[SOUTH].atout)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2665)), h[SOUTH].coeur)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2666)), h[SOUTH].carreau)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2660)), h[SOUTH].pique)
	fmt.Printf("%-40s%s: %s\n", "", string(rune(0x2663)), h[SOUTH].trefle)
}
