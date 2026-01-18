package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "rest_api_golang/internal/services"
)

type CommentHandler struct{ svc *services.CommentService }

func NewCommentHandler(s *services.CommentService) *CommentHandler { return &CommentHandler{svc: s} }

func (h *CommentHandler) Create(c *gin.Context) {
    var req struct{ BookID uint; Content string }
    uidVal, _ := c.Get("user_id")
    userID := uidVal.(uint)

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
    }
    if err := h.svc.Create(req.BookID, userID, req.Content); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, gin.H{"message": "comment created"})
}

func (h *CommentHandler) ListByBook(c *gin.Context) {
    var req struct{ BookID uint }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
    }
    comments, err := h.svc.ListByBook(req.BookID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, comments)
}
