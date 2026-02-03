package handlers

import (
	"example/web-service-gin/models"
	"example/web-service-gin/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AlbumHandler handles HTTP requests for albums.
type AlbumHandler struct {
	service *service.AlbumService
}

// NewAlbumHandler creates a new album handler.
func NewAlbumHandler(albumService *service.AlbumService) *AlbumHandler {
	return &AlbumHandler{
		service: albumService,
	}
}

// GetAlbums responds with the list of all albums as JSON.
func (h *AlbumHandler) GetAlbums(c *gin.Context) {
	albums := h.service.GetAllAlbums()
	c.JSON(http.StatusOK, albums)
}

// GetAlbumByID responds with a single album by ID.
func (h *AlbumHandler) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")

	album, err := h.service.GetAlbumByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, album)
}

// CreateAlbum creates a new album from JSON received in the request body.
func (h *AlbumHandler) CreateAlbum(c *gin.Context) {
	var newAlbum models.Album

	if err := c.ShouldBindJSON(&newAlbum); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, err := h.service.CreateAlbum(newAlbum)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, album)
}

// UpdateAlbum updates an existing album.
func (h *AlbumHandler) UpdateAlbum(c *gin.Context) {
	id := c.Param("id")

	var updatedAlbum models.Album
	if err := c.ShouldBindJSON(&updatedAlbum); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, err := h.service.UpdateAlbum(id, updatedAlbum)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, album)
}

// DeleteAlbum deletes an album by ID.
func (h *AlbumHandler) DeleteAlbum(c *gin.Context) {
	id := c.Param("id")

	if err := h.service.DeleteAlbum(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
