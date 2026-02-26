package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"testcrud/internal/database"
	"testcrud/internal/models"

	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	DB *sql.DB
}

func NewCommentHandler() *CommentHandler {
	return &CommentHandler{DB: database.GetDB()}
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	var input struct {
		Content   string `json:"content" binding:"required"`
		UserID    uint   `json:"user_id" binding:"required"`
		ArticleID uint   `json:"article_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid input: " + err.Error(),
		})
		return
	}

	var comment models.Comment
	err := h.DB.QueryRowContext(c,
		`INSERT INTO comments (content, user_id, article_id, created_at, updated_at) 
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, content, user_id, article_id, created_at, updated_at`,
		input.Content, input.UserID, input.ArticleID,
	).Scan(&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID, &comment.CreatedAt, &comment.UpdatedAt)

	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create comment",
		})
		return
	}

	var user models.User
	userErr := h.DB.QueryRowContext(c,
		"SELECT id, name, email, created_at, updated_at FROM users WHERE id = $1",
		comment.UserID,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if userErr == nil {
		comment.User = user
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Comment created successfully",
		"data":    comment,
	})
}

func (h *CommentHandler) GetAllComments(c *gin.Context) {
	var comments []models.Comment

	rows, err := h.DB.QueryContext(c, `
		SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
		       u.id, u.name, u.email
		FROM comments c
		JOIN users u ON c.user_id = u.id`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch comments",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var comment models.Comment
		var user models.User
		if err := rows.Scan(
			&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
			&comment.CreatedAt, &comment.UpdatedAt,
			&user.ID, &user.Name, &user.Email,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan comment",
			})
			return
		}
		comment.User = user
		comments = append(comments, comment)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Comments fetched successfully",
		"data":       comments,
		"article_id": comments[0].ArticleID,
	})
}

func (h *CommentHandler) GetCommentByID(c *gin.Context) {
	id := c.Param("id")
	var comment models.Comment
	var user models.User

	err := h.DB.QueryRowContext(c, `
		SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
		       u.id, u.name, u.email
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.id = $1`, id).
		Scan(&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
			&comment.CreatedAt, &comment.UpdatedAt,
			&user.ID, &user.Name, &user.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Comment not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch comment",
		})
		return
	}

	comment.User = user

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Comment fetched successfully",
		"data":    comment,
	})
}

func (h *CommentHandler) GetCommentsByArticle(c *gin.Context) {
	articleId := c.Param("article_id")

	// Validate article_id is a number
	articleID, err := strconv.ParseUint(articleId, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid article ID format",
		})
		return
	}

	var comments []models.Comment

	rows, err := h.DB.QueryContext(c, `
		SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
		       u.id, u.name, u.email
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.article_id = $1
		ORDER BY c.created_at ASC`, articleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch comments for article",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var comment models.Comment
		var user models.User
		if err := rows.Scan(
			&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
			&comment.CreatedAt, &comment.UpdatedAt,
			&user.ID, &user.Name, &user.Email,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan comment",
			})
			return
		}
		comment.User = user
		comments = append(comments, comment)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Comments for article fetched successfully",
		"data":    comments,
	})
}

func (h *CommentHandler) GetCommentsByUser(c *gin.Context) {
	userId := c.Param("user_id")

	// Validate user_id is a number
	userID, err := strconv.ParseUint(userId, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid user ID format",
		})
		return
	}

	var comments []models.Comment

	rows, err := h.DB.QueryContext(c, `
		SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
		       a.id, a.title, a.content, a.user_id
		FROM comments c
		JOIN articles a ON c.article_id = a.id
		WHERE c.user_id = $1
		ORDER BY c.created_at ASC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch comments by user",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var comment models.Comment
		var article models.Article
		if err := rows.Scan(
			&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
			&comment.CreatedAt, &comment.UpdatedAt,
			&article.ID, &article.Title, &article.Content, &article.UserID,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan comment",
			})
			return
		}
		comments = append(comments, comment)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Comments by user fetched successfully",
		"data":    comments,
	})
}

func (h *CommentHandler) UpdateComment(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid input: " + err.Error(),
		})
		return
	}

	var comment models.Comment
	err := h.DB.QueryRowContext(c,
		`UPDATE comments SET content = $1, updated_at = NOW() WHERE id = $2
		RETURNING id, content, user_id, article_id, created_at, updated_at`,
		input.Content, id).
		Scan(&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID, &comment.CreatedAt, &comment.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Comment not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update comment",
		})
		return
	}

	var user models.User
	userErr := h.DB.QueryRowContext(c,
		"SELECT id, name, email FROM users WHERE id = $1",
		comment.UserID,
	).Scan(&user.ID, &user.Name, &user.Email)

	h.DB.QueryRowContext(c,
		"SELECT id, title, content, user_id FROM articles WHERE id = $1",
		comment.ArticleID,
	)

	if userErr == nil {
		comment.User = user
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Comment updated successfully",
		"data":       comment,
		"article_id": comment.ArticleID,
	})
}

func (h *CommentHandler) DeleteComment(c *gin.Context) {
	id := c.Param("id")

	var exists bool
	err := h.DB.QueryRowContext(c, "SELECT EXISTS(SELECT 1 FROM comments WHERE id = $1)", id).Scan(&exists)
	if err != nil {
		log.Printf("Delete check error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to check comment",
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Comment not found",
		})
		return
	}

	_, err = h.DB.ExecContext(c, "DELETE FROM comments WHERE id = $1", id)
	if err != nil {
		log.Printf("Delete error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete comment",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Comment deleted successfully",
	})
}
