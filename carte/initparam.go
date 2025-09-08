package carte

const (
	COEUR = iota
	PIQUE
	CARREAU
	TREFLE
	ATOUT
	EXCUSE
)

const (
	NORTH = iota
	WEST
	SOUTH
	EAST
)

var StringPosit = map[int]string{
	0: "NORD",
	1: "OUEST",
	2: "SUD",
	3: "EST",
}

var string_color = map[int]string{
	0: "Coeur",
	1: "Pique",
	2: "Carreau",
	3: "Trèfle",
}

//var Cjoueurs Joueurs ////D

/*
Bool To Int8
*/
//var b2i = map[bool]int8{false: 0, true: 1}

/*
 */
func Next_joueur(j int) (nj int) {
	return (j + 1) % 4
}
