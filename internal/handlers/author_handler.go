package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "rest_api_golang/internal/services"
)

type AuthorHandler struct{ svc *services.AuthorService }

func NewAuthorHandler(s *services.AuthorService) *AuthorHandler { return &AuthorHandler{svc: s} }

func (h *AuthorHandler) Create(c *gin.Context) {
    var req struct{ Name, Bio string }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
    }
    if err := h.svc.Create(req.Name, req.Bio); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, gin.H{"message": "author created"})
}

func (h *AuthorHandler) List(c *gin.Context) {
    authors, err := h.svc.List()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, authors)
}
