package main

import (
	"fmt"
	"log"
	"net/http"

	"groupie-tracker/handlers"
	"groupie-tracker/storage"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	store := storage.NewStore()
	userStore := storage.NewUserStore()
	noteStore := storage.NewNoteStore()

	// Utilisateurs de test (mots de passe hachés)
	hashed1, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	hashed2, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	hashed3, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	userStore.CreateUser("Alice Martin", "alice@pensees.fr", string(hashed1), "teal")
	userStore.CreateUser("Bob Philosophe", "bob@pensees.fr", string(hashed2), "purple")
	userStore.CreateUser("Clara Sage", "clara@pensees.fr", string(hashed3), "amber")

	// Citations par défaut avec images
	store.Create("Albert Einstein", "La vie est une aventure audacieuse ou rien du tout.", "Philosophie", "/static/images/Einstein.jpeg")
	store.Create("Nelson Mandela", "Courageux n'est pas celui qui n'a pas peur, mais celui qui a peur et agit quand même.", "Philosophie", "/static/images/Nelson Mandela photo by Yousef Karsh.jpeg")
	store.Create("Steve Jobs", "La seule façon de faire du bon travail est d'aimer ce que vous faites.", "Philosophie", "/static/images/Steve Jobs.jpeg")
	store.Create("Socrate", "Connais-toi toi-même.", "Philosophie antique", "/static/images/Socrates _ Internet Encyclopedia of Philosophy.jpeg")
	store.Create("Platon", "La beauté resplendira mille fois plus quand le pouvoir cessera de régner.", "Philosophie antique", "/static/images/Platon.jpeg")
	store.Create("Aristote", "L'excellence n'est point un acte, c'est une habitude.", "Philosophie antique", "/static/images/Aristotle.jpeg")
	store.Create("Confucius", "Celui qui déplace une montagne commence par déplacer les petites pierres.", "Sagesse orientale", "/static/images/Confucius Portrait Artwork.jpeg")
	store.Create("Lao Tseu", "Quand on aime vraiment, on ne compte pas les sacrifices.", "Sagesse orientale", "/static/images/Lao Tzu.jpeg")
	store.Create("Bouddha", "La haine ne s'apaise jamais par la haine, mais seulement par l'amour.", "Sagesse orientale", "/static/images/Bouddha.jpeg")
	store.Create("Marcus Aurèle", "Vous avez le pouvoir sur votre esprit, non sur les événements.", "Stoïcisme", "/static/images/Buste de Marc Aurèle.jpeg")
	store.Create("René Descartes", "Je pense, donc je suis.", "Philosophie moderne", "/static/images/René Descartes.jpeg")
	store.Create("Immanuel Kant", "Agis uniquement d'après la maxime dont tu peux vouloir qu'elle devienne une loi universelle.", "Philosophie moderne", "/static/images/Kant Sämtliche Werke Ausnahmslos Alle Werke Von Immanuel Kant In Einer Bindung, Taschenbuch von Immanuel Kant, Ada Luise Sochi, 9781716286452.jpeg")
	store.Create("Friedrich Nietzsche", "Celui qui a un pourquoi vivre peut supporter presque n'importe quel comment.", "Philosophie moderne", "/static/images/placeholder.svg")
	store.Create("Arthur Schopenhauer", "La vie oscille comme un pendule de droite à gauche, entre la douleur et l'ennui.", "Philosophie moderne", "/static/images/Arthur Schopenhauer.jpeg")
	store.Create("Jean-Paul Sartre", "L'existence précède l'essence.", "Existentialisme", "/static/images/Jean Paul Satre.jpeg")
	store.Create("Simone Weil", "La malheur est la seule porte par laquelle on peut entrer dans la vérité.", "Existentialisme", "/static/images/The Supreme Contradictions of Simone Weil.jpeg")
	store.Create("Hannah Arendt", "Le plus grand bien que les hommes puissent faire les uns aux autres est la protection.", "Philosophie politique", "/static/images/Hannah Arendt - Wikipedia.jpeg")
	store.Create("Ludwig Wittgenstein", "Qu'on ne peut pas parler, on doit le passer sous silence.", "Philosophie analytique", "/static/images/Ludwig Wittgenstein - Wikipedia.jpeg")
	store.Create("Bertrand Russell", "Douter de ses croyances fermes est un premier pas vers la sagesse.", "Philosophie analytique", "/static/images/20 citas célebres de Bertrand Russell para repensar tu filosofía de vida.jpeg")
	store.Create("Karl Popper", "La vérité est une chimère, la recherche de la vérité est ce qui compte.", "Philosophie de la science", "/static/images/Popper, Karl Raimund.jpeg")
	store.Create("Michel Foucault", "Le silence est un instrument de pouvoir comme la parole.", "Philosophie contemporaine", "/static/images/Michel Foucault.jpeg")
	store.Create("Claude Lévi-Strauss", "L'homme qui vous plaît est celui qui regarde le monde en face.", "Philosophie contemporaine", "/static/images/Levi Strauss.jpeg")
	store.Create("Épicure", "Le but de la vie est le plaisir, c'est-à-dire l'absence de douleur.", "Philosophie antique", "/static/images/Lucretius.jpeg")
	store.Create("Spinoza", "Deus sive Natura - Dieu ou la Nature, c'est la même chose.", "Rationalisme", "/static/images/BARUCH SPiNOZA.jpeg")
	store.Create("John Locke", "La liberté c'est avoir le droit de faire ce que permet la loi.", "Philosophie politique", "/static/images/placeholder.svg")
	store.Create("Margaret Thatcher", "Le problème avec le socialisme, c'est qu'on finit par manquer d'argent des autres.", "Politique", "/static/images/Margaret Thatcher.jpeg")

	handler := handlers.NewHandler(store)
	handler.SetUserStore(userStore)
	handler.SetNoteStore(noteStore)

	// Routes HTML
	http.HandleFunc("/", handler.Home)
	http.HandleFunc("/collection", handler.Collection)
	http.HandleFunc("/resource/", handler.ResourceDetail)
	http.HandleFunc("/category/", handler.CategoryView)
	http.HandleFunc("/favorites", handler.FavoritesView)
	http.HandleFunc("/favorites/toggle", handler.ToggleFavorite)
	http.HandleFunc("/search", handler.SearchView)
	http.HandleFunc("/about", handler.About)
	http.HandleFunc("/login", handler.Login)
	http.HandleFunc("/register", handler.Register)
	http.HandleFunc("/profile", handler.Profile)
	http.HandleFunc("/logout", handler.Logout)
	http.HandleFunc("/notes/create", handler.CreateNote)
	http.HandleFunc("/notes/delete", handler.DeleteNote)
	http.HandleFunc("/quotes/new", handler.NewQuoteForm)
	http.HandleFunc("/quotes", handler.CreateQuote)
	http.HandleFunc("/quotes/delete", handler.DeleteQuote)

	// Routes API
	http.HandleFunc("/api/me", handler.Me)
	http.HandleFunc("/api/quotes", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handler.GetQuotes(w, r)
		case "POST":
			handler.CreateQuote(w, r)
		default:
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/quotes/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handler.GetQuote(w, r)
		case "PUT":
			handler.UpdateQuote(w, r)
		case "DELETE":
			handler.DeleteQuote(w, r)
		default:
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	// Static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	port := ":8080"
	fmt.Printf("Serveur lancé sur http://localhost%s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
