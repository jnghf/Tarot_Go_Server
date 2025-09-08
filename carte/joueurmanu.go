package carte

import (
	"Tarot_Go_Server/common"

	"fmt"
	"log"
	"strconv"
	"strings"
)

func coherence_carte(choix string) (ok bool) {
	var val string

	choix = strings.ToUpper(choix)
	atcol := choix[len(choix)-1:]
	if choix == "EXC" {
		return true
	} else if atcol == "A" {
		val = choix[0 : len(choix)-1]
		ch, err := strconv.Atoi(val)
		if err == nil && ch > 0 && ch <= 21 {
			return true
		}
	} else if atcol == "C" || atcol == "R" || atcol == "P" || atcol == "T" {
		val = choix[0 : len(choix)-1]
		if val == "V" || val == "C" || val == "D" || val == "R" {
			return true
		} else {
			ch, err := strconv.Atoi(val)
			if err == nil && ch > 0 && ch <= 10 {
				return true
			}
		}
	}
	return false
}

func decode_carte(choix string) (exc, atout bool, color, ind int) {
	choix = strings.ToUpper(choix)
	//fmt.Println("CHOIX: ", choix, choix[len(choix)-1:])
	atcol := choix[len(choix)-1:]
	ch := choix[0 : len(choix)-1]
	if choix == "EXC" { // Excuse
		exc = true
	} else if atcol == "A" { // Atout
		atout = true

		ind, _ = strconv.Atoi(ch)
	} else { // Couleur
		atout = false
		color = strings.Index("CRPT", atcol)
		if color == -1 {
			log.Fatal("Format carte incorrect")
		}
		switch ch {
		case "V":
			ind = 11
		case "C":
			ind = 12
		case "D":
			ind = 13
		case "R":
			ind = 14
		default:
			ind, _ = strconv.Atoi(ch)
		}
	}
	return exc, atout, color, ind
}

func find_carte(client *common.Client, jr int, choix string) (c common.Carte, found bool) {
	var ind int
	var exc = false
	var atout = false
	var color int

	exc, atout, color, ind = decode_carte(choix)
	//fmt.Println(exc, atout, color, ind)

	for _, c := range client.Hand {
		if exc && c.Exc == exc {
			return c, true
		} else if c.Atout && atout {
			if c.Ind == ind {
				return c, true
			}
		} else {
			if !c.Atout && c.Color == color && c.Ind == ind {
				return c, true
			}
		}
	}
	return c, false
}

func Choix_Manu(client *common.Client, entame, jr int) (c common.Carte) {
	var choix string
	var ok bool

	for {
		//fmt.Printf("Choix de la carte: (Atout, Coeur, carreau R, Pique, Trefle\n")
		fmt.Printf("Joueur %d :  ", jr)
		fmt.Scanf("%s", &choix)
		if !coherence_carte(choix) {
			fmt.Println("Format inconnu")
			continue
		}
		c, ok = find_carte(client, jr, choix) // carte dans la main du joueur
		if !ok {
			fmt.Printf("Carte absente de la main du joueur %d\n", jr)
			continue
		}
		//fmt.Println("CarteFind", c) //
		ok, _ := Choix_possible(client, entame, jr, c)
		if ok {
			break
		}
	}

	//fmt.Println("OK ", c)
	return c
}
