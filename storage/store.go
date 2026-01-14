package storage

import (
	"groupie-tracker/models"
	"strings"
	"sync"
)

// Store gère les citations en mémoire
type Store struct {
	quotes map[int]*models.Quote
	mu     sync.RWMutex
	nextID int
}

// NewStore crée une nouvelle instance de Store
func NewStore() *Store {
	return &Store{
		quotes: make(map[int]*models.Quote),
		nextID: 1,
	}
}

// GetAll retourne toutes les citations
func (s *Store) GetAll() []*models.Quote {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quotes := make([]*models.Quote, 0, len(s.quotes))
	for _, q := range s.quotes {
		quotes = append(quotes, q)
	}
	return quotes
}

// GetByCategory retourne les citations d'une catégorie
func (s *Store) GetByCategory(cat string) []*models.Quote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	quotes := make([]*models.Quote, 0)
	for _, q := range s.quotes {
		if q.Category == cat {
			quotes = append(quotes, q)
		}
	}
	return quotes
}

// GetFavorites retourne les citations marquées favorites
func (s *Store) GetFavorites() []*models.Quote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	quotes := make([]*models.Quote, 0)
	for _, q := range s.quotes {
		if q.Favorite {
			quotes = append(quotes, q)
		}
	}
	return quotes
}

// Search recherche texte/author/category (insensible à la casse)
func (s *Store) Search(query string) []*models.Quote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ql := make([]*models.Quote, 0)
	qLower := strings.ToLower(query)
	for _, q := range s.quotes {
		if strings.Contains(strings.ToLower(q.Text), qLower) || strings.Contains(strings.ToLower(q.Author), qLower) || strings.Contains(strings.ToLower(q.Category), qLower) {
			ql = append(ql, q)
		}
	}
	return ql
}

// GetByID retourne une citation par son ID
func (s *Store) GetByID(id int) *models.Quote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.quotes[id]
}

// Create ajoute une nouvelle citation
func (s *Store) Create(author, text string, extras ...string) *models.Quote {
	s.mu.Lock()
	defer s.mu.Unlock()

	cat := "Général"
	img := ""
	if len(extras) > 0 && extras[0] != "" {
		cat = extras[0]
	}
	if len(extras) > 1 && extras[1] != "" {
		img = extras[1]
	}

	quote := &models.Quote{
		ID:        s.nextID,
		Author:    author,
		Text:      text,
		Category:  cat,
		Favorite:  false,
		ImagePath: img,
	}
	s.quotes[s.nextID] = quote
	s.nextID++
	return quote
}

// Update modifie une citation existante
func (s *Store) Update(id int, author, text, category string, favorite *bool) *models.Quote {
	s.mu.Lock()
	defer s.mu.Unlock()
	if quote, exists := s.quotes[id]; exists {
		quote.Author = author
		quote.Text = text
		if category != "" {
			quote.Category = category
		}
		if favorite != nil {
			quote.Favorite = *favorite
		}
		return quote
	}
	return nil
}

// Delete supprime une citation
func (s *Store) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.quotes[id]; exists {
		delete(s.quotes, id)
		return true
	}
	return false
}
