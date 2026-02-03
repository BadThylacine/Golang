package service

import (
	"errors"
	"example/web-service-gin/models"
	"sync"
)

var (
	ErrAlbumNotFound = errors.New("album not found")
	ErrInvalidID     = errors.New("invalid album ID")
)

// AlbumService handles business logic for albums.
type AlbumService struct {
	albums []models.Album
	mu     sync.RWMutex
}

// NewAlbumService creates a new album service with initial data.
func NewAlbumService() *AlbumService {
	return &AlbumService{
		albums: []models.Album{
			{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
			{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
			{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
		},
	}
}

// GetAllAlbums returns all albums.
func (s *AlbumService) GetAllAlbums() []models.Album {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy to prevent external modification
	result := make([]models.Album, len(s.albums))
	copy(result, s.albums)
	return result
}

// GetAlbumByID returns an album by its ID.
func (s *AlbumService) GetAlbumByID(id string) (*models.Album, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	for i := range s.albums {
		if s.albums[i].ID == id {
			album := s.albums[i]
			return &album, nil
		}
	}
	return nil, ErrAlbumNotFound
}

// CreateAlbum adds a new album.
func (s *AlbumService) CreateAlbum(album models.Album) (*models.Album, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Check if ID already exists
	for i := range s.albums {
		if s.albums[i].ID == album.ID {
			return nil, errors.New("album with this ID already exists")
		}
	}
	
	s.albums = append(s.albums, album)
	return &album, nil
}

// UpdateAlbum updates an existing album.
func (s *AlbumService) UpdateAlbum(id string, album models.Album) (*models.Album, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for i := range s.albums {
		if s.albums[i].ID == id {
			album.ID = id // Ensure ID matches
			s.albums[i] = album
			return &album, nil
		}
	}
	return nil, ErrAlbumNotFound
}

// DeleteAlbum removes an album by ID.
func (s *AlbumService) DeleteAlbum(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	for i := range s.albums {
		if s.albums[i].ID == id {
			s.albums = append(s.albums[:i], s.albums[i+1:]...)
			return nil
		}
	}
	return ErrAlbumNotFound
}

