# Casino virtuel

Casino en jetons fictifs (aucun argent réel). Pile ou face + bouton de recharge : quand le solde est inférieur à 1 €, on attend 30 secondes pour récupérer 10 €.

## Structure

- `main.go`, `go.mod` : version avec serveur Go (le solde et le chrono sont gérés côté serveur)
- `static/` : page servie par le serveur Go
- `docs/` : version 100 % statique pour GitHub Pages (solde dans le navigateur, via localStorage)

## Lancer la version Go

```
go run .
```

Puis ouvrir http://localhost:8080

## Publier sur GitHub Pages

1. Pousser le dépôt sur GitHub.
2. Settings > Pages > Source : "Deploy from a branch".
3. Branche `main`, dossier `/docs`, puis Save.
4. Le site sera en ligne à `https://<ton-pseudo>.github.io/<nom-du-depot>/`.

GitHub Pages n'héberge que des fichiers statiques : le serveur Go n'y tourne pas, d'où le dossier `docs/` séparé.

## Version moderne (docs/)

`docs/index.html` contient la nouvelle interface : roulette européenne avec roue animée, plateau de mise complet (numéros, couleurs, pair/impair, douzaines), pile ou face avec pièce 3D et recharge de 10 € toutes les 30 s. Elle tourne entièrement dans le navigateur.

Jeux ajoutés : blackjack (3:2, le croupier reste à 17, doublement possible) et video poker Jacks or Better (garde les cartes puis tire).

Menu principal : l'accueil propose les quatre jeux sous forme de tuiles illustrées (dessins en CSS, aucune image externe). Le bouton « ← Menu » du haut permet d'y revenir.

Machine à sous : 3 rouleaux, levier à baisser, ligne du milieu. Trois 7 = jackpot (×500 la mise), puis 💎 ×100, ⭐ ×40, 🔔 ×20, 🍋 ×10, 🍒 ×8 ; deux cerises rendent la mise.

Nouveaux jeux : Texas Hold'em (contre 2 adversaires virtuels), Baccarat, Craps (Pass / Don't pass), Sic Bo, Money Wheel et Keno. Le Video Poker était déjà présent.
