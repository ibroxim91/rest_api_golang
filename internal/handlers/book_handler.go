package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "rest_api_golang/internal/services"
)

type BookHandler struct{ svc *services.BookService }

func NewBookHandler(s *services.BookService) *BookHandler { return &BookHandler{svc: s} }

func (h *BookHandler) Create(c *gin.Context) {
    var req struct{ Title string; AuthorID uint }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
    }
    if err := h.svc.Create(req.Title, req.AuthorID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, gin.H{"message": "book created"})
}

func (h *BookHandler) List(c *gin.Context) {
    books, err := h.svc.List()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, books)
}
