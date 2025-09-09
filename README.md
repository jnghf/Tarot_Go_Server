
# TAROT_GO - JEU de CARTES

## Présentation

- Tarot_Go est un jeu de Tarot qui se joue à 4 joueurs, écrit en **go** avec l'interface graphique **fyne** .
- Ces joueurs peuvent être des humains ou être simulés par l'ordinateur.
- Tarot_Go se compose d'un logiciel serveur et d'un logiciel client associé à chaque joueur.
- Le serveur peut gérer plusieurs groupes de 4 joueurs.

![](./preview/Jeu01.png)


## Règles du Jeu

### Cartes  
  78 cartes:  
      - 4 couleurs (Coeur,Pique,Carreau,Trèfle de 14 cartes)  
          - Roi, Dame, Cavale, Valet, 10, ..... ,1  
      - 21 atouts (1 à 21) qui ont priorité sur les couleurs  
      - l'Excuse  
      - Le 21, le 1 et l'Excuse sont les 3 bouts  
  
### Distribution  
    Le Donneur distribue les cartes 3 par 3 dans le sens contraire des aiguilles  
    d'une montre.
    Au cours de la distribution un talon de 6 cartes appelé le chien est constitué.
    A l'issue de la distribution, chaque joueur détient 18 cartes
  
    Chaque joueur peut faire une enchère en montant sur l'enchère précédente
      - Dans l'ordre: Garde, Garde sans Chien, Garde Contre Chien, Chelem
      - Dans de cas d'une "Garde", le joueur doit faire un écart (Utiliser  
        le Chien et créer un nouveau Chien)

Les règles complètes du jeu peuvent être trouvées sur le site de la FFT

https://www.fftarot.fr/assets/documents/R-RO201206.pdf


## Limitations
Actuellement, le logiciel ne gère pas:
- L'annonce de Poignée
- Le Petit Sec
- Le jeu à 5 joueurs

l'IA est rudimentaire et en cours de développement.


## Installation

### Installer GO  
- Installer Golang sur les differentes machines 
- Installer la librairie graphique Fyne sur les machines Client.

### Clone Projet

`git clone git@github.com:TonPseudoGitHub/Tarot_Go_Server.git`

`git clone git@github.com:TonPseudoGitHub/Tarot_Go_Client.git`
 
### Compilation 
  
`cd Tarot_Go_Server`  
`go build -o ./Server.exe`

`cd ../Tarot_Go_Client`  
`go build -o ./Client.exe`

### Compilation expresse

`./compil`

## Lancement

### Lancement du server sur une machine  
  `./Tarot_Go_Server/Server.exe`

### Lancement du Client sur chaque machine Client  
  `./Tarot_Go_Client/Client.exe -host=192.168.0.92` (adresse IP Server)  

    L'interface de saisie de Nom s'affiche
  
![](./preview/Nom_Play_Bord.png)  

![](./preview/Nom_Comp_Bord.png)  

  - Entrer le nom du joueur  
  - Sélectionner Joueur ou Computer  
  - Valider (OK)  
Si la sélection est "Computer", le logiciel Ajoutera "(IA") au nom.  

## Déroulement

L'interface graphique du Client est affichée.  

### Enchères

Lorsque les 4 clients (d'un groupe) sont démarrés  
Une interface de choix d'enchères est visualisée.

![](./preview/Encheres.png)

Le joueur situé après le Donneur effectue son choix.  
Puis les joueurs suivants qui ne peuvent que surenchérir  

### Ecart

Si l'enchère maximum est 'Garde', Le chien est visualisé pour  
les 4 clients.  

![](./preview/Ecart01.png)

Le preneur doit alors bâtir son nouveau chien qui ne  
sera pas visible par les autres joueurs.

![](./preview/Ecart02.png)

Le Preneur envoie les cartes qu'il ne désire pas sans sa main  
en cliquant sur les cartes du Chien.  

Il sélectionnera les nouvelles cartes du Chien  en cliquant sur  
les cartes de la Main.  

Le Chien final doit avoir 6 cartes et ne pas comporter de Rois  
ou d'Atouts.  

Valider l'Ecart.  

Dans le cas très improbable où toutes les cartes de la main  
seraient des Atouts et des Rois, le Preneur peut conserver des  
Atouts (sauf 1, 21, Excuse) dans son Chien.  

![](./preview/Ecart03.png)


### Jeu

A la fin des Enchères (Sans Chien, Contre-Chien, Chelem)  
où à l'issue de l'Ecart, chaque fenêtre Client présente sa propre Main.  

### Description de l'interface Client  

- La barre de la fenêtre donne le nom du joueur.  
- Chaque choix joueur sera affiché au Nord, Ouest, Sud et Est et sera  
  surmonté de son Nom (+ "(IA)") si le joueur est simulé par l'ordinateur.  
- Le nombre de points actuel de chaque joueur est affiché sur le côté.
- Le joueur devant effectuer un choix est encadré en rouge.  

Est affiché également:
- Le nom du Donneur,  
- Le nom du Preneur,  
- L'enchère demandée.  
  
![](./preview/Jeu01.png)

- Chaque joueur joue chacun à son tour en cliquant sur une carte de la Main.  
- Le gagnant du pli sera le premier à jouer pour le pli suivant.  

### Cohérence du choix du joueur

Le logiciel vérifie la cohérence du choix du joueur:  
- Le joueur doit fournir la couleur demandée ou couper,  
- En cas de surcoupe, le joueur doit monter,  
- Le joueur doit choisir Atout et monter (si possible),
- ...
  
la carte choisie n'est pas autorisée, un message d'alerte sera affiché.  

### Fin de Partie

A l'issue des 18 plis:  
- Le logiciel recherche le gagnant de la partie et calcule les points.  
- Les cartes sont redistribuées (le donneur est le joueurs suivant le précédent donneur)
- Une nouvelle partie débute (Enchères, Ecart, Jeu)

## Analyse des parties

Chaque partie est enregistrée dans un fichier journalier dans le répertoire
Server/parties/
Eléments enregistrés:
- les mains
- le chien
- la main du preneur après l'écart
- le chien du preneur après l'écart
- le numéro de partie
- le preneur
- l'enchère
- les 18 plis
- les points des plis réalisés par le preneur
- le score du preneur pour la partie

![](./preview/parties.png)

## Lancement de 4 Joueurs
Le script Client/lct4Clients permet de lancer 4 joueurs.
On peut définir pour chaque fenêtre Joueur:
- le titre de la fenêtre
- si le débuggage est activé
- l'adresse du Server
- le nom du joueur
- le mode :
  - Joueur: Player
  - IA:     Computer
  
![](./preview/4Joueurs.png)

En déclarant les 4 joueurs en mode IA, on peut voir les 4 joueurs
s'affronter automatiquement.
