package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"groupie-tracker/models"
	"groupie-tracker/storage"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	store     *storage.Store
	userStore *storage.UserStore
	noteStore *storage.NoteStore
	tmpl      *template.Template
}

func NewHandler(store *storage.Store) *Handler {
	funcMap := template.FuncMap{
		"split": func(s, sep string) []string { return strings.Split(s, sep) },
		"slice": func(s string, start, end int) string {
			if start < 0 {
				start = 0
			}
			if end > len(s) {
				end = len(s)
			}
			if start > end {
				return ""
			}
			return s[start:end]
		},
		"upper": strings.ToUpper,
	}

	tmpl := template.Must(template.New("templates").Funcs(funcMap).ParseGlob("templates/*.html"))
	return &Handler{store: store, tmpl: tmpl}
}

func (h *Handler) SetUserStore(userStore *storage.UserStore) {
	h.userStore = userStore
}

func (h *Handler) SetNoteStore(noteStore *storage.NoteStore) {
	h.noteStore = noteStore
}

// helper: extract ID from path with given prefix
func extractIDFromPath(prefix string, r *http.Request) (int, error) {
	idStr := strings.TrimPrefix(r.URL.Path, prefix)
	idStr = strings.Trim(idStr, "/")
	if idStr == "" {
		return 0, errors.New("ID manquant")
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// GetQuotes retourne toutes les citations en JSON
func (h *Handler) GetQuotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	quotes := h.store.GetAll()
	json.NewEncoder(w).Encode(quotes)
}

// GetQuote retourne une citation en JSON basée sur l'URL /api/quotes/{id}
func (h *Handler) GetQuote(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := extractIDFromPath("/api/quotes/", r)
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}
	quote := h.store.GetByID(id)
	if quote == nil {
		http.Error(w, "Citation non trouvée", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(quote)
}

// CreateQuote supporte JSON (API) et formulaire HTML (redirect)
func (h *Handler) CreateQuote(w http.ResponseWriter, r *http.Request) {
	// HTML form submission
	if r.Method == http.MethodPost && strings.Contains(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}
		author := strings.TrimSpace(r.FormValue("author"))
		text := strings.TrimSpace(r.FormValue("text"))
		category := strings.TrimSpace(r.FormValue("category"))
		if author == "" || text == "" {
			http.Error(w, "L'auteur et le texte sont obligatoires", http.StatusBadRequest)
			return
		}
		h.store.Create(author, text, category)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// API JSON
	if r.Method == http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		var quote models.Quote
		if err := json.NewDecoder(r.Body).Decode(&quote); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}
		if quote.Author == "" || quote.Text == "" {
			http.Error(w, "L'auteur et le texte sont obligatoires", http.StatusBadRequest)
			return
		}
		newQuote := h.store.Create(quote.Author, quote.Text, quote.Category)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newQuote)
		return
	}

	// Fallback: méthode non autorisée
	http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
}

// UpdateQuote met à jour une citation via API PUT
func (h *Handler) UpdateQuote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	id, err := extractIDFromPath("/api/quotes/", r)
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}
	var quote models.Quote
	if err := json.NewDecoder(r.Body).Decode(&quote); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}
	if quote.Author == "" || quote.Text == "" {
		http.Error(w, "L'auteur et le texte sont obligatoires", http.StatusBadRequest)
		return
	}
	updated := h.store.Update(id, quote.Author, quote.Text, quote.Category, nil)
	if updated == nil {
		http.Error(w, "Citation non trouvée", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(updated)
}

// DeleteQuote supporte API DELETE et formulaire HTML POST pour suppression
func (h *Handler) DeleteQuote(w http.ResponseWriter, r *http.Request) {
	// HTML form POST to /quotes/delete
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/quotes/delete") {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}
		idStr := r.FormValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "ID invalide", http.StatusBadRequest)
			return
		}
		h.store.Delete(id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// API DELETE /api/quotes/{id}
	if r.Method == http.MethodDelete {
		id, err := extractIDFromPath("/api/quotes/", r)
		if err != nil {
			http.Error(w, "ID invalide", http.StatusBadRequest)
			return
		}
		if !h.store.Delete(id) {
			http.Error(w, "Citation non trouvée", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
}

// ListQuotesHTML affiche la page principale avec toutes les citations
func (h *Handler) ListQuotesHTML(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Quotes []*models.Quote
	}{
		Quotes: h.store.GetAll(),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "collection.html", data); err != nil {
		http.Error(w, "Erreur template collection", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// NewQuoteForm affiche le formulaire de création
func (h *Handler) NewQuoteForm(w http.ResponseWriter, r *http.Request) {
	data := struct{}{}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "form.html", data); err != nil {
		http.Error(w, "Erreur template form", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// Home affiche la page d'accueil
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Quotes []*models.Quote
	}{Quotes: h.store.GetAll()}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "home.html", data); err != nil {
		http.Error(w, "Erreur template home", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// Collection affiche la collection complète
func (h *Handler) Collection(w http.ResponseWriter, r *http.Request) {
	data := struct{ Quotes []*models.Quote }{Quotes: h.store.GetAll()}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "collection.html", data); err != nil {
		http.Error(w, "Erreur template collection", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// ResourceDetail affiche une ressource par ID
func (h *Handler) ResourceDetail(w http.ResponseWriter, r *http.Request) {
	id, err := extractIDFromPath("/resource/", r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	q := h.store.GetByID(id)
	if q == nil {
		http.NotFound(w, r)
		return
	}
	data := struct {
		Quote          *models.Quote
		Bio            string
		Interpretation string
	}{Quote: q, Bio: getBio(q.Author), Interpretation: interpretQuote(q)}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "resource.html", data); err != nil {
		http.Error(w, "Erreur template resource", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// getBio retourne une courte biographie pour quelques auteurs connus
func getBio(author string) string {
	bios := map[string]string{
		"Albert Einstein":     "Albert Einstein (1879–1955) révolutionne la physique du XXe siècle. Né en Allemagne, il rejoint la Suisse puis les États-Unis. Sa théorie de la relativité restreinte (1905) puis générale (1915) change notre compréhension de l'espace, du temps et de la gravité. Bien qu'homme de science, Einstein était aussi un penseur humaniste profond, inquiet pour le destin de l'humanité, pacifiste convaincu. Sa curiosité insatiable et sa capacité à remettre en question les certitudes le distinguent — il aimait dire « l'imagination est plus importante que la connaissance ».",
		"Nelson Mandela":      "Nelson Rolihlahla Mandela (1918–2013) incarne la lutte pour la justice et la dignité humaine. En Afrique du Sud, il combat l'apartheid pendant 27 ans de prison sans renoncer. Sa philosophie : la réconciliation sans vengeance, le courage face à la peur, l'unité dans la diversité. Président de l'Afrique du Sud de 1994 à 1999, il guide son pays vers la démocratie. Mandela enseigne que le vrai leadership consiste à se servir des autres, non à régner sur eux.",
		"Steve Jobs":          "Steve Jobs (1955–2011) redéfinit l'intersection entre technologie et humanités. Cofondateur d'Apple, il croit que la passion est essentielle pour accomplir un grand travail. Jobs crée des produits révolutionnaires — Macintosh, iPod, iPhone, iPad — obsédé par la simplicité, le design et l'expérience utilisateur. Adopté, survivant d'un cancer, il vit avec l'urgence. Son héritage transcende les gadgets : inspirer les gens à poursuivre leur vision.",
		"Socrate":             "Socrate (470–399 av. J.-C.) ne laisse aucun écrit mais révolutionne la pensée grecque par le dialogue. Il parcourt Athènes questionnant citoyens et politiciens, exposant leur prétention au savoir. Sa méthode — la maïeutique — accouche les esprits de la vérité. Accusé de corrompre la jeunesse et d'impiété, il refuse de fuir. Son exécution par le poison devient un acte philosophique : il privilégie ses principes à la vie. Socrate enseigne que l'examen de soi est le début de toute sagesse.",
		"Platon":              "Platon (428–348 av. J.-C.), élève et admirateur de Socrate, fonde l'Académie à Athènes. Ses dialogues, mettant Socrate en scène, explorent justice, beauté, vertu et vérité. Sa théorie des Formes proposent que le monde visible est une ombre ; la vraie réalité réside dans les idées éternelles et immatérielles. Politique et pédagogue, il rêve d'une cité juste dirigée par des philosophes-rois. Platon demeure une fondation de la pensée occidentale.",
		"Aristote":            "Aristote (384–322 av. J.-C.), élève de Platon, se détourne des Formes pour étudier le monde tel qu'il est. Logicien, biologiste, éthicien, politologue — ses intérêts englobent tout. Il invente le concept d'eudaimonia (le bien suprême, l'épanouissement). Précepteur d'Alexandre le Grand, il établit le Lycée à Athènes. Ses œuvres — souvent compactées et fragmentaires — restent des références pour sciences et philosophie. Aristote privilégie l'observation et la raison pratique.",
		"Confucius":           "Confucius (551–479 av. J.-C.), sage chinois, reformule la morale et l'ordre social. Son enseignement — recueilli dans les Analectes — met l'accent sur la piété filiale, le respect des anciens et l'harmonie sociale. Le concept du junzi (l'homme vertueux) inspire des générations. Confucius croit qu'à travers l'autodiscipline et la bienveillance, la société prospère. Son influence façonne les civilisations asiatiques pendant millénaires. Pour lui, la vertu personnelle précède la gouvernance.",
		"Lao Tseu":            "Lao Tseu (les dates restent débattues) est traditionnellement l'auteur du Tao Te Ching, fondement du taoïsme. Contrairement à Confucius, il prône non l'action mais l'inaction, le wu wei — l'harmonie avec la nature plutôt que la force du volontarisme. Le Tao (la Voie) est ineffable, éternel, sans forme — source de tous les êtres. Lao Tseu enseigne la simplicité, la fluidité, l'acceptation du changement. Son philosophie : moins d'effort, plus d'harmonie avec l'univers.",
		"Bouddha":             "Siddhartha Gautama, le Bouddha (563–483 av. J.-C.), abandonne richesse et confort pour chercher la vérité. Sous l'arbre de la Bodhi, il atteint l'illumination. Le bouddhisme qu'il fonde rejette le ritualisme et la hiérarchie ; chacun peut accéder au Nirvana. Les Quatre Nobles Vérités — la souffrance, son origine, sa cessation, le chemin — forment son cœur. Bouddha insiste sur la compassion, le non-attachement et la vigilance. Son enseignement se propage d'Asie en Asie, offrant des voies spirituelles variées.",
		"Marcus Aurèle":       "Marcus Aurelius (121–180 ap. J.-C.), empereur romain et stoïcien, rédige ses Pensées en marge de ses responsabilités guerrières. Bien qu'au pouvoir, il demeure humble, conscient de la fragilité humaine et du temps. Le stoïcisme lui enseigne : accepter ce qui n'est pas en notre pouvoir, perfectionner ce qui l'est. Sa vision pratique de la vertu — courage, justice, sagesse, tempérance — guide quotidiennement. Marcus Aurèle prouve qu'un leader puissant peut privilégier la raison et la rectitude.",
		"René Descartes":      "René Descartes (1596–1650), mathématicien et philosophe français, révolutionne la méthode scientifique. Son Discours de la Méthode énonce le doute méthodique : douter de tout pour trouver une certitude inébranlable. Cogito, ergo sum (je pense, donc je suis) devient son fondement. Descartes sépare le mental du physique, inaugurant problèmes qui hantent encore la philosophie. Sa ambition : appliquer le rigor mathématique à la métaphysique. Il fonde la pensée moderne.",
		"Immanuel Kant":       "Immanuel Kant (1724–1804) ne quitte jamais Königsberg, mais sa pensée parcourt le monde. Copernican Turn : l'esprit ne se moule pas sur les choses, mais les choses sur l'esprit. L'Impératif Catégorique — agis comme si ton action devenait loi universelle — redéfinit la morale rationnelle. Kant refuse dogmatisme et scepticisme ; la raison humaine possède limites et puissance. Son critique de la raison pure structurent la philosophie moderne. Kant inspire respect scrupuleux du droit et de la dignité.",
		"Friedrich Nietzsche": "Friedrich Nietzsche (1844–1900), penseur provocateur, demande : qu'advient-il si Dieu n'existe pas ? Au-delà du bien et du mal, il réévalue toutes les valeurs. Le surhomme transcende la morale des esclaves via créativité et puissance. Critique du nihilisme christiano-platonicien, il affirme la vie malgré souffrance. Nietzsche plaide pour authentiqité, originalité, acceptation du tragique. Sa pensée — violente, poétique — fascine et trouble ; souvent mal comprise, trop souvent exploitée.",
		"Arthur Schopenhauer": "Arthur Schopenhauer (1788–1860) peint un univers sombre : à la racine du réel gît la Volonté aveugle, source de souffrance et désir incessant. Pessimiste, il ne préconise pas le désespoir mais la compassion et l'ascèse. La musique dépasse le voile ; la négation de la volonté apporte paix. Influencé par l'hindouisme, Schopenhauer offre une alternative à l'optimisme occidental. Ses idées inspirent Wagner, Freud, bouddhistes. La souffrance est réelle ; y répondre avec sagesse.",
		"Jean-Paul Sartre":    "Jean-Paul Sartre (1905–1980), père de l'existentialisme, proclame : l'existence précède l'essence. Nous ne sommes pas des essences figées ; nous nous créons par nos choix. Cette liberté radicale impose responsabilité totale. Mauvaise foi : se fuir en prétendant n'être que rôles. Sartre embrasse engagement politique, littérature, philosophie fusionnées. L'absurdité n'excuse pas l'inaction ; au contraire, elle requiert engagement authentique. Liberté terrifiante, liberté glorieuse.",
		"Simone Weil":         "Simone Weil (1909–1943), mystique et activiste, fusionne pensée théorique et engagement corps-et-âme. Elle travaille en usine pour comprendre l'oppression ; elle voyage en Espagne, inspire des militants pour la justice. Weil explore l'attention, la compassion, le contact avec le divin par la souffrance. Décédée jeune, elle laisse essais fragmentaires mais profonds. Ses idées sur la décréation du moi — laisser Dieu agir plutôt que d'affirmer son ego — proposent spiritualité radicale.",
		"Hannah Arendt":       "Hannah Arendt (1906–1975), théoricienne politique allemande-américaine, analyse le totalitarisme et la condition humaine. Elle fuit le nazisme. Son ouvrage magistral, Le Système totalitaire, déchire les voiles sur le mal politique. Arendt distingue le public du privé, l'action de l'œuvre. Elle défend le pluralisme, le droit de penser différemment. Banalité du mal : le danger provient moins des monstres que des bureaucrates qui obéissent sans question. Son pensée reste urgente.",
		"Ludwig Wittgenstein": "Ludwig Wittgenstein (1889–1951), philosophe mystérieux, révolutionne la philosophie du langage. Son Tractatus affirme : ce qui peut être dit, peut être dit clairement. Puis il se rétracte : le langage est jeu aux règles multiples. Wittgenstein refuse les grands systèmes ; il guérit nos concepts malades par dissolution, non solution. Ascète, il vend sa fortune, enseigne, même travaille comme infirmier. Sa pensée : clarté, rigueur, humilité devant les limites du langage.",
		"Bertrand Russell":    "Bertrand Russell (1872–1970), logicien et humaniste, incarne l'intellectuel engagé. Pioneer de la logique symbolique, il révolutionne fondements des mathématiques. Russell milite pour le pacifisme, le féminisme, l'éducation rationnelle. Critique acérée des religions, il défend néanmoins la curiosité et la liberté de pensée. Son doute systématique protège contre le dogmatisme. Russell croit : la pensée critique est arme contre la bêtise ; aucune autorité ne doit l'étouffer.",
		"Karl Popper":         "Karl Popper (1902–1994), philosophe des sciences, propose le falsificationnisme. Une théorie est scientifique si elle peut être réfutée ; la science progresse en éliminant erreurs. Critique des utopies totalitaires, il défend la démocratie libérale ouverte. Popper croit au progrès par essais, erreurs, critique constructive. Pas de certitude absolue, mais avancée patiente. Ses idées structurent l'épistémologie moderne et inspirent des penseurs politiques soucieux de liberté.",
		"Michel Foucault":     "Michel Foucault (1926–1984), archéologue du savoir, révèle relations cachées entre pouvoir et connaissance. Aucun savoir n'est neutre ; tous sont produits dans contextes de pouvoir. Histoire de la folie, de la sexualité, des prisons — Foucault démontre comment institutions contrôlent corps et esprits. Pourtant, il voit aussi résistance, transgression. Son pensée libère de faux universels ; elle politise savoirs qui semblaient apolitiques. Foucault : connaissance = pouvoir, mais pouvoir ≠ domination totale.",
		"Claude Lévi-Strauss": "Claude Lévi-Strauss (1908–2009), fondateur du structuralisme en anthropologie, découvre l'ordre caché derrière l'apparent chaos. Derrière la diversité des mythes, rituels, kinships gît une structure universelle. L'esprit humain, partout, fonctionne selon logiques similaires. Lévi-Strauss refuse l'hiérarchie civilisation/sauvagerie ; chaque culture est logiquement élaborée. Son Pensée sauvage et Mythologiques ouvrent nouveaux horizons. Humanisme : reconnaître son semblable, même lointain.",
		"Épicure":             "Épicure (341–270 av. J.-C.), mal compris pendant siècles, ne prêche pas la débauche mais la sagesse. Vrai plaisir ? liberté, amitié, philosophie, repas simples. Déjà riche en faux désirs, le cours vers accumulation rend malheureux. Épicure se retire à son Jardin avec amis ; ensemble, ils discutent, rient, explorent la vie bonne. Pas de crainte des dieux, pas d'ambition politique — la retraite philosophique suffit. Son épicuréisme : raffinement dans la modération.",
		"Spinoza":             "Baruch Spinoza (1632–1677) écrit dans la clandestinité. Pour lui, Dieu et Nature sont identiques (Deus sive Natura) ; une substance infinie, une totalité englobant tout. Pas créateur transcendant mais immanence. L'éthique de Spinoza : connaître vraiment la Nature, c'est augmenter notre joie et puissance. L'amour de la Nature mène à l'amour des autres. Système moniste, joyeux malgré son apparence austère. Spinoza inspire joie dans la connaissance, solidarité cosmique.",
		"John Locke":          "John Locke (1632–1704), empiriste anglais, fonde la pensée politique libérale. L'esprit nait comme tabula rasa (table rase) ; expérience seule le remplit. Politiquement, il défend droits naturels — vie, liberté, propriété. Gouvernements existent pour protéger ces droits, par consentement des gouvernés. Locke inspire Déclaration d'Indépendance américaine. Tolérance religieuse, séparation des pouvoirs, contrat social — son héritage structure démocraties modernes.",
		"Margaret Thatcher":   "Margaret Hilda Thatcher (1925–2013), première ministre britannique (1979–1990), révolutionne politique conservatrice. Fille d'épicier, chimiste de formation, elle incarne mobilité sociale et rigueur. Thatcher défend capitalisme de marché, réduction des syndicats, réarmement nucléaire. Son style direct — pas de compromis, autorité ferme — façonne image de Femme de fer. Critique la dépendance à l'État ; elle promeut responsabilité individuelle. Légacy : transformations économiques et sociales en Grande-Bretagne, débats persistent sur impact.",
	}
	if b, ok := bios[author]; ok {
		return b
	}
	return "Biographie en curation — penseur majeur dont l'héritage continue à éclairer notre compréhension du monde et de nos responsabilités."
}

// interpretQuote propose une interprétation riche et contextualisée d'une citation
func interpretQuote(q *models.Quote) string {
	// interprétations détaillées basées sur l'auteur
	switch q.Author {
	case "Albert Einstein":
		return "Einstein nous invite à repenser notre rapport à l'existence. Face aux conventions, au conformisme, il appelle à l'audace intellectuelle et existentielle. La vie n'est pas une liste de tâches à cocher mais une aventure mystérieuse où l'on risque son confort pour découvrir. Cette citation résonne particulièrement chez ceux qui sentent l'appel d'une vie plus authentique, plus créative. Elle parle aussi à l'urgence : nous ne disposons que d'une seule existence ; comment la vivons-nous ?"
	case "Nelson Mandela":
		return "Mandela sépare deux concepts souvent confondus : la peur et la lâcheté. La peur est humaine, universelle. Mais le courage n'est pas son absence ; c'est l'action malgré elle. Ses 27 ans de prison témoignent de cette philosophie : il avait peur, mais agissait pour la justice. Cette citation inspire quiconque hésite à se lever pour ses convictions. Elle redéfinit le héroïsme non comme absence de peur mais comme dépassement. Elle dit : ta peur ne t'excuse pas d'agir."
	case "Steve Jobs":
		return "Jobs fusionne passion et excellence. Combien de gens travaillent sans amour pour ce qu'ils font ? Le travail occupe une large part de notre vie. Si nous ne l'aimons pas, nous risquons l'ennui, le ressentiment. Mais aimer son travail transforme tout : effort devient jeu, obstacles deviennent défis. Jobs rappelle aussi que qualité provient de celui qui se soucie profondément. Son héritage montre qu'une vision passionnée peut changer industrie entière."
	case "Socrate":
		return "Le connais-toi toi-même platonicien ouvre abîme de réflexion. Connaître son ignorance est commencement de sagesse. Socrate exposait prétentieux qui pensaient savoir sans avoir réfléchi. Aujourd'hui, en ère d'informations massives et opinions rapides, cette maxime est prophétique. Avant de juger, de décider, de critiquer, demandons-nous : me connais-je vraiment ? Quels sont mes biais, mes motivations cachées ? L'auto-examen éclaire pensée juste."
	case "Platon":
		return "Platon, via cette image de la beauté resplendissante, contraste pouvoir corrupteur et vérité libératrice. Quand le pouvoir règne, il assombrit, opprime, distort. Quand cesse sa tyrannie, la beauté — de la vérité, de la vertu, de l'âme — jaillit. Vision optimiste : détruire structures oppressives libère naturellement le meilleur en nous. Cette citation parle à ceux combattant injustice : ne perdez pas espoir. Sous la domination gît beauté emprisonnée."
	case "Aristote":
		return "Aristote rejette l'idée qu'excellence est grâce inné ou acte isolé. C'est habit acquis, vertu construite quotidiennement. Dire une action juste ne suffit pas ; être juste exige répétition, discipline, jusqu'à ce que justice devienne seconde nature. Cela s'applique à tout : courage, générosité, sagesse. La vie bonne résulte de pratique persévérante. Citation pratique qui dit : tu n'es pas fixé par tes gènes ou ton passé ; tes actes répétés te façonnent."
	case "Confucius":
		return "Confucius valorise persévérance et transformation graduée. Déplacer montagne symbolise tâche titanesque. Mais ne commençant que par petites pierres, elle devient possible. Leçon de patience, d'humilité, de focus sur ce qui dépend de nous. Applicable à apprentissage, réforme sociale, croissance personnelle. Pas de révolution magique ; transformation progressive par effort constant. Cela encourage modestie : chacun contribue sa pierre à l'édifice collectif."
	case "Lao Tseu":
		return "Apparemment paradoxal, le message taoïste s'oppose à activisme forcené. Amour vrai demande lâcher-prise, accepter. Sacrifices excessifs construisent ressentiment. Authentique amour s'épanouit sans violence à soi. Lao Tseu propose voie médiane : implication sincère sans forcer, donner sans compter. En psychologie moderne, cela rappelle : relations saines requièrent équilibre, respect du bien-être propre et d'autrui. Aimer, c'est aussi préserver sa liberté."
	case "Bouddha":
		return "Bouddha diagnostique : haine engendre haine, cycle infini de réaction. Seul amour — compassion, bienveillance — brise le cycle. Cela demande force extraordinaire : ne pas rendre coup pour coup mais répondre par compréhension. Bouddha ne prêche pas naïveté ; il reconnaît blessure mais appelle transcendance. Applicable à conflits personnels, familiaux, politiques. Message révolutionnaire : pardon n'est pas faiblesse mais sagesse transformatrice."
	case "Marcus Aurèle":
		return "Stoïcisme pratique de Marcus. Distingue dichotomie de contrôle : événements extérieurs nous échappent ; notre esprit, nous l'habitons. Bien que empereur puissant, il récuse illusion du contrôle total. La tranquillité provient de cette distinction : pourquoi craindre ce qu'on ne peut changer ? Concentrons-nous sur pensées, jugements, réactions — domaine où notre puissance réside vraiment. Sagesse rassérénante pour notre époque d'anxiété."
	case "René Descartes":
		return "Descartes invite doute radical. Pas nihilisme mais outil. Doute tout jusqu'à atteindre l'indubitable : le fait même que tu doutes prouves tu penses, donc tu existes. Fondement solide trouvé, on peut rebâtir connaissance rigoureusement. Leçon moderne : ne crois pas aveuglément ; questionne sources, logique, suppositions. Pensée claire naît de doute méthodique. Particulièrement pertinent en ère de désinformation : d'où vient cette information ? Pourquoi y croire ?"
	case "Immanuel Kant":
		return "Kant propose test éthique : peux-tu vouloir que ton action devienne loi universelle ? Cela évite hypocrisie. Si tu tricherais seul mais non si tous trichent, ton action échoue le test. Morale n'est pas conséquence (utile pour moi) mais principe. Respct mutuel requiert universalité. Citation révolutionne éthique : ne calcule pas avantage mais vise dignité de tous. Redéfinit civilisation comme respect des principes universels de justice."
	case "Friedrich Nietzsche":
		return "Nietzsche admet l'absurde : pourquoi vivre si mort attend ? Mais au lieu de renoncer, il affirme : celui qui possède 'pourquoi' endure 'comment'. Sens se crée, non se découvre. Douleur, défaites, mortalité deviennent matière pour construire vie significative. Appel à créativité existentielle : forge ta propre finalité. Particulièrement pour ceux traversant crise : ta souffrance n'est pas invalidante si elle nourrit projet personnel."
	case "Jean-Paul Sartre":
		return "Essence précède existence signifie : avant d'être, tu es prédéfini (mur est mur avant d'être bâti). Mais humain arrive d'abord au monde, PUIS se crée par choix. Liberté vertigineuse : nul ne peut décider pour toi. Responsabilité aussi : tu ne peux accuser Dieu, nature ou circonstance de qui tu es. Mauvaise foi : prétendre être prisonnier de nature. Sartre émeut et terrifie : tu es libre, doublement seul. Mais aussi : tu peux changer."
	case "Simone Weil":
		return "Weil en usine, sans confort, reconnaît malheur de ceux exploités. Paradoxalement, elle voit aussi mystique. Accepter souffrance non masochiquement mais comme porte vers vérité. Mystique opère par décréation : laisser agir Dieu plutôt que d'imposer volonté ego. Cela ne signifie pas passivité mais lâcher-prise, transcendance. Application moderne : cultiver attention aux autres, descendre en soi, découvrir spiritualité non religieuse. Weil trouble et inspire profondément."
	case "Hannah Arendt":
		return "Arendt révèle danger ordinaire. Totalitarisme n'est pas créé seulement par monsters mais par bureaucrates obéissants, braves gens qui ne questionnent pas. Éichmann, organisateur de génocide, disait simplement obéir. Cela horrifie : où est complicité ? La banalité du mal enseigne : vigilance morale n'est pas luxe mais nécessité. Chacun doit penser par soi-même, refuser conformisme aveugle. Message urgent pour sociétés modernes où conformité prime."
	case "Ludwig Wittgenstein":
		return "Wittgenstein refuse pseudo-profondeur. Pensée devient claie quand langage devient clair. Trop de confusion philosophique vient de jeux de mots, métaphores oubliées, concepts flous. Cela exige travail patient : démêler langage, exposer absurdités. Citation libère : certaines 'grandes questions' sont mal posées, sans sens réel. Clarifier ne résout pas tout mais guérit beaucoup. Applicable : clarifiez langage en débats publics ; beaucoup d'incompréhensions disparaissent."
	case "Bertrand Russell":
		return "Russell promeut pensée libre contre dogmatisme. Douter de convictions fermes est acte courageux. Religions, traditions, pouvoirs établis comptent sur certitude ; fragile dès qu'on questionne. Russell croit que progrès requiert doute : sciences avancent par réfutation ; démocratie prospère par débat. Dans notre époque de bulles informationnelles et certitudes renforcées, message de Russell résonne : continue à douter, à demander, à explorer."
	case "Karl Popper":
		return "Popper distingue science de pseudoscience via falsificationnisme. Scientifique offre test réfutant théorie ; pseudoscience se protège, refuse test. Cela inspire humilité : science n'atteint pas vérité absolue mais s'approche par élimination d'erreurs. Politiquement, Popper défend société ouverte : intolérance envers intolérance protège pluralisme. Application : cherche à réfuter tes idées, pas à les valider. Sois prêt à changer. Doute fécond."
	case "Michel Foucault":
		return "Foucault révèle que silence n'est jamais neutre ; c'est forme de pouvoir. Faire taire est domination. Savoir quelle parole est permise, interdite, valorisée révèle structures de pouvoir. Cela libère : reconnaître silence permet le briser. LGBTQ+, opprimés, marginalisés découvrent voix en lisisant Foucault. Citation exhorte à écouter ceux que société réduit au silence. Elle politise acte de parler : ta voix compte ; qu'on ne la subtilise pas."
	case "Claude Lévi-Strauss":
		return "Lévi-Strauss démythifie hiérarchie civilisation/sauvagerie. Pensée dite sauvage est aussi élaborée, logique, sophistiquée que notre science. Elle classe, organise, symbolise différemment. Regarder celui qui nous plaît face à face signifie : reconnaître humanité égale malgré différence. Humanisme cosmique : ton cousin lointain, sa culture, sa vision du monde mérite respect égal. Cela appelle fin de colonialisme intellectuel."
	case "Épicure":
		return "Épicure propose vie bonne simple : amis, conversation, nourriture modérée, absence de peur. Contentement vient non d'accumulation mais de clarté sur besoins réels. Tant de consommateurs poursuivent plaisir par achats ; Épicure dit : faux plaisir. Vrai plaisir : liberté spirituelle, liens authentiques, philosophie. Citation subversive pour matérialisme : richesse n'achète pas bonheur ; sagesse de discernement si. Applicable : questionne tes désirs ; combien sont réels ?"
	case "Spinoza":
		return "Spinoza fonde joie dans connaissance. Plus on comprend Nature (Dieu), plus augmente notre joie et puissance. Contraire de dépression : passivité, non-connaissance. Spinoza donne réponse joyeuse à nihilisme : oui, univers est neutre, mais notre compréhension le change. Nous sommes partie de totalité ; nous croître améliore tout. Éthique spinoziste : aime connaître, célèbre intelligence. Relie politique (solidarité) et épistémologie (joie de savoir)."
	case "John Locke":
		return "Locke fonde droits humains non sur révélation mais sur raison et expérience. Chacun naît libre, propriétaire de soi. Gouvernement légitime seulement s'il protège ces droits par consentement. Révolutionnaire : remet en question royauté divine, hiérarchies naturelles. Citation inspire démocratie, républiques, révolutions. Héritage : si gouvernement viole droits, peuple peut résister. Aujourd'hui : interroge autorité au-delà gouvernement. Corps respecté ? Données protégées ? Consentement vérifié ?"
	case "Margaret Thatcher":
		return "Thatcher formule critique du socialisme en formule choc : ressources sont finies ; dépendre d'État mène ruine. Citation reflète sa conviction que responsabilité individuelle, marché, initiative privée créent prospérité. Opposée : accent sur État-providence, redistribution. Thatcher elle-même incarne cette vision : auto-faite, déterminée, résistante. Débat persiste : protéger marché ou citoyens vulnérables ? Sa citation pousse réflexion : comment financer services publics durably ? Où passe limite entre aide et dépendance ?"
	default:
		// fallback élaboré
		return "Cette citation incarne la sagesse du penseur dans sa recherche de vérité. Elle s'inscrit dans dialogue séculaire sur comment vivre, connaître, justefier. Résonance profonde dépend de ta propre quête : que cherches-tu ? Quelle lumière cette pensée projette-t-elle sur ta situation ? Lire un penseur, c'est poser miroir à soi-même."
	}
}

// CategoryView affiche les ressources d'une catégorie
func (h *Handler) CategoryView(w http.ResponseWriter, r *http.Request) {
	cat := strings.TrimPrefix(r.URL.Path, "/category/")
	if cat == "" {
		http.NotFound(w, r)
		return
	}
	data := struct {
		Category string
		Quotes   []*models.Quote
	}{Category: cat, Quotes: h.store.GetByCategory(cat)}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "category.html", data); err != nil {
		http.Error(w, "Erreur template category", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// FavoritesView affiche les favoris
func (h *Handler) FavoritesView(w http.ResponseWriter, r *http.Request) {
	data := struct{ Quotes []*models.Quote }{Quotes: h.store.GetFavorites()}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "favorites.html", data); err != nil {
		http.Error(w, "Erreur template favorites", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// ToggleFavorite bascule l'état favori via formulaire POST
func (h *Handler) ToggleFavorite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}
	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}
	q := h.store.GetByID(id)
	if q == nil {
		http.NotFound(w, r)
		return
	}
	fav := !q.Favorite
	h.store.Update(id, q.Author, q.Text, q.Category, &fav)
	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

// SearchView affiche les résultats de recherche
func (h *Handler) SearchView(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	results := h.store.Search(q)
	data := struct {
		Query  string
		Quotes []*models.Quote
	}{Query: q, Quotes: results}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "search.html", data); err != nil {
		http.Error(w, "Erreur template search", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// About affiche la page à-propos
func (h *Handler) About(w http.ResponseWriter, r *http.Request) {
	data := struct{}{}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "about.html", data); err != nil {
		http.Error(w, "Erreur template about", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// Login affiche la page de connexion
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		// Vérifier les credentials
		user := h.userStore.GetUserByEmail(email)
		if user == nil {
			// Ne pas révéler si l'email existe
			data := struct {
				Error string
			}{Error: "Email ou mot de passe incorrect"}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			h.tmpl.ExecuteTemplate(w, "header.html", data)
			h.tmpl.ExecuteTemplate(w, "login.html", data)
			h.tmpl.ExecuteTemplate(w, "footer.html", data)
			return
		}

		// Comparer le mot de passe haché
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			data := struct {
				Error string
			}{Error: "Email ou mot de passe incorrect"}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			h.tmpl.ExecuteTemplate(w, "header.html", data)
			h.tmpl.ExecuteTemplate(w, "login.html", data)
			h.tmpl.ExecuteTemplate(w, "footer.html", data)
			return
		}

		// Créer une session
		sessionID := generateSessionID()
		h.userStore.CreateSession(sessionID, user)

		// Définir le cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   86400 * 30, // 30 jours
		})

		// Rediriger vers le profil
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	data := struct {
		Error string
	}{Error: ""}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(w, "Erreur template login", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// Register affiche la page de création de compte
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}

		name := r.FormValue("name")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirm := r.FormValue("confirm")

		// Validation basique
		if name == "" || email == "" || password == "" {
			http.Error(w, "Tous les champs sont requis", http.StatusBadRequest)
			return
		}

		if password != confirm {
			http.Error(w, "Les mots de passe ne correspondent pas", http.StatusBadRequest)
			return
		}

		// Vérifier si l'utilisateur existe
		if h.userStore.GetUserByEmail(email) != nil {
			http.Error(w, "Cet email est déjà utilisé", http.StatusBadRequest)
			return
		}

		// Créer l'utilisateur avec un avatar aléatoire
		avatars := []string{"teal", "purple", "amber", "rose", "blue"}
		avatar := avatars[len(email)%len(avatars)]

		// Hacher le mot de passe
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Erreur serveur", http.StatusInternalServerError)
			return
		}

		h.userStore.CreateUser(name, email, string(hashed), avatar)

		// Rediriger vers le login
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := struct{}{}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "register.html", data); err != nil {
		http.Error(w, "Erreur template register", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// generateSessionID crée un ID de session unique
func generateSessionID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// getSessionUser récupère l'utilisateur de la session via cookie
func (h *Handler) getSessionUser(r *http.Request) *models.UserSession {
	if h.userStore == nil {
		return nil
	}
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil
	}
	return h.userStore.GetSession(cookie.Value)
}

// LoginUpdated avec authentification réelle
func (h *Handler) LoginUpdated(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Requête invalide", http.StatusBadRequest)
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		// Vérifier si le compte est temporairement verrouillé
		if h.userStore.IsLocked(email) {
			data := struct{ Error string }{Error: "Compte temporairement bloqué. Réessayez plus tard."}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			h.tmpl.ExecuteTemplate(w, "header.html", data)
			h.tmpl.ExecuteTemplate(w, "login.html", data)
			h.tmpl.ExecuteTemplate(w, "footer.html", data)
			return
		}

		// Vérifier les credentials
		user := h.userStore.GetUserByEmail(email)
		if user == nil {
			// Ne pas révéler si l'email existe
			data := struct{ Error string }{Error: "Email ou mot de passe incorrect"}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			h.tmpl.ExecuteTemplate(w, "header.html", data)
			h.tmpl.ExecuteTemplate(w, "login.html", data)
			h.tmpl.ExecuteTemplate(w, "footer.html", data)
			return
		}

		// Comparer le mot de passe haché
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			// Incrémenter le compteur d'échecs et informer l'utilisateur
			h.userStore.IncrementFailed(email)
			data := struct{ Error string }{Error: "Email ou mot de passe incorrect"}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			h.tmpl.ExecuteTemplate(w, "header.html", data)
			h.tmpl.ExecuteTemplate(w, "login.html", data)
			h.tmpl.ExecuteTemplate(w, "footer.html", data)
			return
		}

		// Réinitialiser les tentatives et créer la session
		h.userStore.ResetFailed(email)
		sessionID := generateSessionID()
		h.userStore.CreateSession(sessionID, user)

		// Définir le cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   86400 * 30, // 30 jours
		})

		// Rediriger vers le profil
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	data := struct {
		Error string
	}{Error: ""}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.tmpl.ExecuteTemplate(w, "header.html", data)
	h.tmpl.ExecuteTemplate(w, "login.html", data)
	h.tmpl.ExecuteTemplate(w, "footer.html", data)
}

// Profile affiche le profil utilisateur
func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	session := h.getSessionUser(r)
	if session == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user := h.userStore.GetUserByID(session.UserID)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	quotes := h.store.GetAll()
	userFavorites := make([]*models.Quote, 0)
	userAdded := make([]*models.Quote, 0)

	// Séparer les favoris et les citations ajoutées
	for _, q := range quotes {
		if q.Favorite {
			userFavorites = append(userFavorites, q)
		}
		// Citations avec ID > 25 sont ajoutées par l'utilisateur
		if q.ID > 25 {
			userAdded = append(userAdded, q)
		}
	}

	// Récupérer les notes de l'utilisateur
	userNotes := h.noteStore.GetNotesByUserID(user.ID)

	data := struct {
		User        *models.User
		Favorites   []*models.Quote
		Added       []*models.Quote
		Notes       []*models.Note
		CurrentUser string
		IsLoggedIn  bool
	}{
		User:        user,
		Favorites:   userFavorites,
		Added:       userAdded,
		Notes:       userNotes,
		CurrentUser: user.Name,
		IsLoggedIn:  true,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "header.html", data); err != nil {
		http.Error(w, "Erreur template header", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "profile.html", data); err != nil {
		http.Error(w, "Erreur template profile", http.StatusInternalServerError)
		return
	}
	if err := h.tmpl.ExecuteTemplate(w, "footer.html", data); err != nil {
		http.Error(w, "Erreur template footer", http.StatusInternalServerError)
		return
	}
}

// Logout supprime la session
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Me retourne les informations de l'utilisateur connecté en JSON
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	session := h.getSessionUser(r)
	if session == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	user := h.userStore.GetUserByID(session.UserID)
	if user == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	resp := struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Email  string `json:"email"`
		Avatar string `json:"avatar"`
	}{ID: user.ID, Name: user.Name, Email: user.Email, Avatar: user.Avatar}
	json.NewEncoder(w).Encode(resp)
}

// CreateNote crée une nouvelle note pour l'utilisateur connecté
func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	session := h.getSessionUser(r)
	if session == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	h.noteStore.CreateNote(session.UserID, content)
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

// DeleteNote supprime une note de l'utilisateur connecté
func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	session := h.getSessionUser(r)
	if session == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête invalide", http.StatusBadRequest)
		return
	}

	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}

	h.noteStore.DeleteNote(id)
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}
