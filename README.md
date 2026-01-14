Citations — Application Go (Web + API JSON)

Application web simple permettant de gérer des citations via une interface HTML et une API JSON.
Elle utilise exclusivement la librairie standard Go, sans framework externe, avec templates HTML, CSS statique, et stockage en mémoire.

Fonctionnalités

Affichage de toutes les citations

Ajout et suppression via formulaire HTML

API JSON complète (CRUD)

Templates HTML simples

Stockage en mémoire (non persistant)

Route de Health Check (/health)

Exécution
Prérequis

Go 1.21+

Démarrage
go run main.go

Accès

Interface utilisateur :
http://localhost:8080

API JSON :
http://localhost:8080/api/quotes

Routes
Interface web
Méthode	Route	Description
GET	/	Affiche toutes les citations + formulaire
GET	/quotes/new	Formulaire d'ajout
POST	/quotes	Création via formulaire
POST	/quotes/delete	Suppression via formulaire
GET	/health	Health Check
API JSON
Méthode	Route	Description
GET	/api/quotes	Liste des citations
POST	/api/quotes	Création (JSON)
GET	/api/quotes/{id}	Récupération
PUT	/api/quotes/{id}	Mise à jour
DELETE	/api/quotes/{id}	Suppression
Structure du projet
.
├── main.go                => Entrée & routes
├── models/
│   └── quote.go           => Struct Citation + logique modèle
├── handlers/
│   └── quote.go           => Handlers HTTP + rendu template
├── storage/
│   └── store.go           => Stockage en mémoire
├── templates/
│   ├── index.html         => Listing + formulaire
│   └── new.html           => Formulaire d'ajout
└── static/
    └── style.css          => CSS statique

Description des composants
1. Stockage en mémoire

Gestion dans store.go

Utilisation d'une map map[int]Quote

Auto-incrément pour les IDs

⚠ Données perdues au redémarrage

2. Modèle

quote.go définit la struct :

type Quote struct {
    ID      int
    Author  string
    Content string
}

3. Handlers Web

Rendu via html/template

Communication avec le store

Utilisation des formulaires HTML

4. API JSON

Encodage/décodage via encoding/json

CRUD complet

Réponses codées en HTTP status propres

5. Templates

Simples, côté serveur

Pas de JS obligatoire

Pas de framework front