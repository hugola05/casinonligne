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
