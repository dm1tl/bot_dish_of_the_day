package session

import (
	"sync"

	"bot_for_messenger/internal/dish"
)

type Store struct {
	mu       sync.RWMutex
	sessions map[int64]*UserSession
}

func NewStore() *Store {
	return &Store{sessions: make(map[int64]*UserSession)}
}

func (s *Store) Reset(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, userID)
}

func (s *Store) StartSelection(userID int64) *UserSession {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := NewUserSession(StepMealType)
	s.sessions[userID] = session
	return session.Clone()
}

func (s *Store) Get(userID int64) (*UserSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[userID]
	if !ok {
		return nil, false
	}
	return session.Clone(), true
}

func (s *Store) Update(userID int64, fn func(*UserSession)) (*UserSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[userID]
	if !ok {
		return nil, false
	}
	fn(session)
	return session.Clone(), true
}

func (s *Store) SetDishes(userID int64, dishes []dish.Dish) (*UserSession, bool) {
	return s.Update(userID, func(session *UserSession) {
		session.GeneratedDishes = append([]dish.Dish(nil), dishes...)
		session.SelectedDish = nil
		session.CurrentStep = StepDishResults
		session.Generating = false
	})
}

func (s *Store) SetRecipe(userID int64, selected dish.Dish, recipe dish.Recipe) (*UserSession, bool) {
	return s.Update(userID, func(session *UserSession) {
		session.SelectedDish = &selected
		if session.Recipes == nil {
			session.Recipes = make(map[string]dish.Recipe)
		}
		session.Recipes[dish.NormalizeName(selected.Name)] = recipe
		session.CurrentStep = StepDishRecipe
		session.Generating = false
	})
}

func (s *Store) TryBeginGeneration(userID int64) (*UserSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[userID]
	if !ok || session.Generating {
		return nil, false
	}
	session.Generating = true
	return session.Clone(), true
}

func (s *Store) EndGeneration(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if session, ok := s.sessions[userID]; ok {
		session.Generating = false
	}
}
