package common

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

// Structure représentant un client
type Client struct {
	Conn    *websocket.Conn
	Mu      sync.Mutex
	Nom     string
	Groupe  *Groupe
	Pos     int
	Hand    []Carte
	Plis    []Carte
	RxCarte bool
	RxEnch  bool
	OkEnch  bool
	Auto    bool
	Score   int
	Points  int
	Memo    [4]MemoJoueur
	Chasse  bool
}

type Color [14]int
type MemoJoueur struct {
	Exc    int
	Atout  [21]int
	Colors [4]Color
}

// Structure représentant un groupe de clients
type Groupe struct {
	ID         int
	Joueurs    map[*Client]bool
	Messages   chan Message
	Paq        Paquet
	Chien      []Carte
	Pli        [4]Carte
	Enchere    string
	Donneur    int
	Preneur    int    ///
	NomPreneur string ///
	NumPartie  int
	JoueurExc  int
}

// Définition des structures pour les messages
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Carte struct {
	Exc   bool
	Atout bool
	Bout  bool
	Color int
	Ind   int
	Val   int
}

type Paquet [78]Carte

const NB_PARTIESMAX = 1
const TEST_MAIN = true

const MAXPLIS = 18 // 4 //  par défaut 18

const (
	PASSE = iota
	GARDE
	SANSCHIEN
	CONTRECHIEN
	CHELEM
	FIN
)

var MapEnchere = map[int]string{
	0: "PASSE",
	1: "GARDE",
	2: "SANS CHIEN",
	3: "CONTRE CHIEN",
	4: "CHELEM",
}
var EnchVal = []string{"Passe", "Garde", "Sans Chien", "Contre Chien", "Chelem"}

/*
Recherche Client dans un Groupe de Clients
*/
func FindClient(client *Client, ipos int) (l *Client) {
	for l, _ = range client.Groupe.Joueurs {
		if l.Pos == ipos {
			return l
		}
	}
	return nil
}

func FindClientByName(client *Client, nom string) (l *Client) {
	for l, _ = range client.Groupe.Joueurs {
		if l.Nom == nom {
			return l
		}
	}
	return nil
}

func FindPreneurByName(client *Client, namePreneur string) int {
	for l, _ := range client.Groupe.Joueurs {
		if l.Nom == namePreneur {
			return l.Pos
		}
	}
	return -1
}
