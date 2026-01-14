package storage

import (
	"groupie-tracker/models"
	"sync"
	"time"
)

type NoteStore struct {
	notes  map[int]*models.Note
	nextID int
	mu     sync.RWMutex
}

func NewNoteStore() *NoteStore {
	return &NoteStore{
		notes:  make(map[int]*models.Note),
		nextID: 1,
	}
}

func (ns *NoteStore) CreateNote(userID int, content string) *models.Note {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	note := &models.Note{
		ID:        ns.nextID,
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now().Format("2006-01-02 15:04"),
	}
	ns.notes[ns.nextID] = note
	ns.nextID++
	return note
}

func (ns *NoteStore) GetNotesByUserID(userID int) []*models.Note {
	ns.mu.RLock()
	defer ns.mu.RUnlock()

	result := make([]*models.Note, 0)
	for _, note := range ns.notes {
		if note.UserID == userID {
			result = append(result, note)
		}
	}
	return result
}

func (ns *NoteStore) DeleteNote(id int) {
	ns.mu.Lock()
	defer ns.mu.Unlock()

	delete(ns.notes, id)
}
