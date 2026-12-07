package main

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"net/http"
	"sync"
	"time"
)

const (
	SoldeInitial  = 100.0
	SeuilRecharge = 1.0
	GainRecharge  = 10.0
	DelaiRecharge = 30 * time.Second
)

type Joueur struct {
	mu            sync.Mutex
	Solde         float64
	debutRecharge time.Time
}

var joueur = &Joueur{Solde: SoldeInitial}

type Reponse struct {
	Solde   float64 `json:"solde"`
	Message string  `json:"message"`
	Gagne   *bool   `json:"gagne,omitempty"`
	Reste   int     `json:"reste,omitempty"`
}

func ecrire(w http.ResponseWriter, code int, r Reponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(r)
}

func pileOuFace() bool {
	n, _ := rand.Int(rand.Reader, big.NewInt(2))
	return n.Int64() == 0
}

func handleSolde(w http.ResponseWriter, r *http.Request) {
	joueur.mu.Lock()
	defer joueur.mu.Unlock()
	ecrire(w, 200, Reponse{Solde: joueur.Solde})
}

func handleMiser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mise  float64 `json:"mise"`
		Choix string  `json:"choix"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ecrire(w, 400, Reponse{Message: "requête invalide"})
		return
	}

	joueur.mu.Lock()
	defer joueur.mu.Unlock()

	if req.Choix != "pile" && req.Choix != "face" {
		ecrire(w, 400, Reponse{Solde: joueur.Solde, Message: "choix invalide"})
		return
	}
	if req.Mise <= 0 || req.Mise > joueur.Solde {
		ecrire(w, 400, Reponse{Solde: joueur.Solde, Message: "mise invalide"})
		return
	}

	resultatPile := pileOuFace()
	gagne := (req.Choix == "pile") == resultatPile
	if gagne {
		joueur.Solde += req.Mise
	} else {
		joueur.Solde -= req.Mise
	}

	msg := "Perdu !"
	if gagne {
		msg = "Gagné !"
	}
	ecrire(w, 200, Reponse{Solde: joueur.Solde, Message: msg, Gagne: &gagne})
}

func handleDebutRecharge(w http.ResponseWriter, r *http.Request) {
	joueur.mu.Lock()
	defer joueur.mu.Unlock()

	if joueur.Solde >= SeuilRecharge {
		ecrire(w, 400, Reponse{Solde: joueur.Solde, Message: "recharge non disponible"})
		return
	}
	if joueur.debutRecharge.IsZero() {
		joueur.debutRecharge = time.Now()
	}
	reste := int((DelaiRecharge-time.Since(joueur.debutRecharge)).Seconds()) + 1
	if reste < 0 {
		reste = 0
	}
	ecrire(w, 200, Reponse{Solde: joueur.Solde, Message: "recharge lancée", Reste: reste})
}

func handleRecuperer(w http.ResponseWriter, r *http.Request) {
	joueur.mu.Lock()
	defer joueur.mu.Unlock()

	if joueur.debutRecharge.IsZero() {
		ecrire(w, 400, Reponse{Solde: joueur.Solde, Message: "aucune recharge en cours"})
		return
	}
	ecoule := time.Since(joueur.debutRecharge)
	if ecoule < DelaiRecharge {
		reste := int((DelaiRecharge-ecoule).Seconds()) + 1
		ecrire(w, 400, Reponse{Solde: joueur.Solde, Message: "trop tôt", Reste: reste})
		return
	}
	joueur.Solde += GainRecharge
	joueur.debutRecharge = time.Time{}
	ecrire(w, 200, Reponse{Solde: joueur.Solde, Message: "+10 € récupérés !"})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/solde", handleSolde)
	mux.HandleFunc("POST /api/miser", handleMiser)
	mux.HandleFunc("POST /api/recharge/debut", handleDebutRecharge)
	mux.HandleFunc("POST /api/recharge/recuperer", handleRecuperer)
	mux.Handle("/", http.FileServer(http.Dir("./static")))

	http.ListenAndServe(":8080", mux)
}
