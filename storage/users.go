package storage

import (
	"groupie-tracker/models"
	"sync"
	"time"
)

type UserStore struct {
	users    map[int]*models.User
	nextID   int
	mu       sync.RWMutex
	sessions map[string]*models.UserSession // sessionID -> User
	// failedAttempts tracks login failures by email
	failedAttempts map[string]*failedAttempt
}

func NewUserStore() *UserStore {
	return &UserStore{
		users:          make(map[int]*models.User),
		nextID:         1,
		sessions:       make(map[string]*models.UserSession),
		failedAttempts: make(map[string]*failedAttempt),
	}
}

type failedAttempt struct {
	Count       int
	LastAttempt time.Time
	LockedUntil time.Time
}

// IncrementFailed increments failure count for given email and returns current count.
// If threshold is reached, it sets a lockout duration.
func (us *UserStore) IncrementFailed(email string) int {
	us.mu.Lock()
	defer us.mu.Unlock()
	fa, ok := us.failedAttempts[email]
	if !ok {
		fa = &failedAttempt{Count: 0}
		us.failedAttempts[email] = fa
	}
	now := time.Now()
	// reset count if last attempt was long ago
	if now.Sub(fa.LastAttempt) > 30*time.Minute {
		fa.Count = 0
	}
	fa.Count++
	fa.LastAttempt = now
	// lock after 5 failed attempts for 15 minutes
	if fa.Count >= 5 {
		fa.LockedUntil = now.Add(15 * time.Minute)
	}
	return fa.Count
}

// ResetFailed resets failure tracking for given email.
func (us *UserStore) ResetFailed(email string) {
	us.mu.Lock()
	defer us.mu.Unlock()
	delete(us.failedAttempts, email)
}

// IsLocked returns true if the given email is currently locked out.
func (us *UserStore) IsLocked(email string) bool {
	us.mu.RLock()
	defer us.mu.RUnlock()
	fa, ok := us.failedAttempts[email]
	if !ok {
		return false
	}
	return time.Now().Before(fa.LockedUntil)
}

func (us *UserStore) CreateUser(name, email, password, avatar string) *models.User {
	us.mu.Lock()
	defer us.mu.Unlock()

	user := &models.User{
		ID:       us.nextID,
		Name:     name,
		Email:    email,
		Password: password,
		Avatar:   avatar,
	}
	us.users[us.nextID] = user
	us.nextID++
	return user
}

func (us *UserStore) GetUserByEmail(email string) *models.User {
	us.mu.RLock()
	defer us.mu.RUnlock()

	for _, user := range us.users {
		if user.Email == email {
			return user
		}
	}
	return nil
}

func (us *UserStore) GetUserByID(id int) *models.User {
	us.mu.RLock()
	defer us.mu.RUnlock()

	return us.users[id]
}

func (us *UserStore) CreateSession(sessionID string, user *models.User) {
	us.mu.Lock()
	defer us.mu.Unlock()

	us.sessions[sessionID] = &models.UserSession{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
	}
}

func (us *UserStore) GetSession(sessionID string) *models.UserSession {
	us.mu.RLock()
	defer us.mu.RUnlock()

	return us.sessions[sessionID]
}

func (us *UserStore) DeleteSession(sessionID string) {
	us.mu.Lock()
	defer us.mu.Unlock()

	delete(us.sessions, sessionID)
}
