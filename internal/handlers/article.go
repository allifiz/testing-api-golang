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

type ArticleHandler struct {
	DB *sql.DB
}

func NewArticleHandler() *ArticleHandler {
	return &ArticleHandler{DB: database.GetDB()}
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var input struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		UserID  uint   `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid input: " + err.Error(),
		})
		return
	}

	var article models.Article
	err := h.DB.QueryRowContext(c,
		`INSERT INTO articles (title, content, user_id, created_at, updated_at) 
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, title, content, user_id, created_at, updated_at`,
		input.Title, input.Content, input.UserID,
	).Scan(&article.ID, &article.Title, &article.Content, &article.UserID, &article.CreatedAt, &article.UpdatedAt)

	if err != nil {
		log.Printf("Database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to create article",
		})
		return
	}

	var user models.User
	userErr := h.DB.QueryRowContext(c,
		"SELECT id, name, email, created_at, updated_at FROM users WHERE id = $1",
		article.UserID,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if userErr != nil {
		log.Printf("Error fetching user for embedding: %v", userErr)
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Article created successfully",
			"data":    article,
		})
		return
	}

	article.User = user

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Article created successfully",
		"data":    article,
	})
}

func (h *ArticleHandler) GetAllArticles(c *gin.Context) {
	var articles []models.Article

	rows, err := h.DB.QueryContext(c, `
		SELECT a.id, a.title, a.content, a.user_id, a.created_at, a.updated_at, 
		       u.id, u.name, u.email, u.created_at, u.updated_at
		FROM articles a 
		JOIN users u ON a.user_id = u.id`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch articles",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var article models.Article
		var user models.User
		if err := rows.Scan(
			&article.ID, &article.Title, &article.Content, &article.UserID,
			&article.CreatedAt, &article.UpdatedAt,
			&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan article",
			})
			return
		}
		article.User = user

		commentRows, err := h.DB.QueryContext(c, `
			SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
			       u.id, u.name, u.email
			FROM comments c
			JOIN users u ON c.user_id = u.id
			WHERE c.article_id = $1
			ORDER BY c.created_at ASC`, article.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to fetch comments for article",
			})
			return
		}

		var comments []models.Comment
		for commentRows.Next() {
			var comment models.Comment
			var commentUser models.User
			if err := commentRows.Scan(
				&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
				&comment.CreatedAt, &comment.UpdatedAt,
				&commentUser.ID, &commentUser.Name, &commentUser.Email,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"message": "Failed to scan comment",
				})
				commentRows.Close()
				return
			}
			comment.User = commentUser
			comments = append(comments, comment)
		}
		commentRows.Close()

		article.Comments = comments
		articles = append(articles, article)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Articles fetched successfully",
		"data":    articles,
	})
}

func (h *ArticleHandler) GetArticleByID(c *gin.Context) {
	id := c.Param("id")
	var article models.Article
	var user models.User

	err := h.DB.QueryRowContext(c, `
		SELECT a.id, a.title, a.content, a.user_id, a.created_at, a.updated_at,
		       u.id, u.name, u.email
		FROM articles a 
		JOIN users u ON a.user_id = u.id 
		WHERE a.id = $1`, id).
		Scan(&article.ID, &article.Title, &article.Content, &article.UserID,
			&article.CreatedAt, &article.UpdatedAt,
			&user.ID, &user.Name, &user.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Article not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch article",
		})
		return
	}

	article.User = user

	rows, err := h.DB.QueryContext(c, `
		SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
		       u.id, u.name, u.email
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.article_id = $1
		ORDER BY c.created_at ASC`, article.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch comments for article",
		})
		return
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		var commentUser models.User
		if err := rows.Scan(
			&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
			&comment.CreatedAt, &comment.UpdatedAt,
			&commentUser.ID, &commentUser.Name, &commentUser.Email,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan comment",
			})
			return
		}
		comment.User = commentUser
		comments = append(comments, comment)
	}

	article.Comments = comments

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Article fetched successfully",
		"data":    article,
	})
}

func (h *ArticleHandler) GetArticlesByUser(c *gin.Context) {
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

	var articles []models.Article

	rows, err := h.DB.QueryContext(c, `
		SELECT a.id, a.title, a.content, a.user_id, a.created_at, a.updated_at,
		       u.id, u.name, u.email
		FROM articles a
		JOIN users u ON a.user_id = u.id
		WHERE a.user_id = $1
		ORDER BY a.created_at DESC`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to fetch articles for user",
		})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var article models.Article
		var user models.User
		if err := rows.Scan(
			&article.ID, &article.Title, &article.Content, &article.UserID,
			&article.CreatedAt, &article.UpdatedAt,
			&user.ID, &user.Name, &user.Email,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to scan article",
			})
			return
		}
		article.User = user

		commentRows, err := h.DB.QueryContext(c, `
			SELECT c.id, c.content, c.user_id, c.article_id, c.created_at, c.updated_at,
			       u.id, u.name, u.email
			FROM comments c
			JOIN users u ON c.user_id = u.id
			WHERE c.article_id = $1
			ORDER BY c.created_at ASC`, article.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to fetch comments for article",
			})
			return
		}

		var comments []models.Comment
		for commentRows.Next() {
			var comment models.Comment
			var commentUser models.User
			if err := commentRows.Scan(
				&comment.ID, &comment.Content, &comment.UserID, &comment.ArticleID,
				&comment.CreatedAt, &comment.UpdatedAt,
				&commentUser.ID, &commentUser.Name, &commentUser.Email,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"message": "Failed to scan comment",
				})
				commentRows.Close()
				return
			}
			comment.User = commentUser
			comments = append(comments, comment)
		}
		commentRows.Close()

		article.Comments = comments
		articles = append(articles, article)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Articles for user fetched successfully",
		"data":    articles,
	})
}

func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Title   string `json:"title"`
		Content string `json:"content"`
		UserID  uint   `json:"user_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid input: " + err.Error(),
		})
		return
	}

	var article models.Article
	err := h.DB.QueryRowContext(c,
		`UPDATE articles SET title = $1, content = $2, user_id = $3, updated_at = NOW() WHERE id = $4
		RETURNING id, title, content, user_id, created_at, updated_at`,
		input.Title, input.Content, input.UserID, id).
		Scan(&article.ID, &article.Title, &article.Content, &article.UserID, &article.CreatedAt, &article.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Article not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to update article",
		})
		return
	}

	var user models.User
	userErr := h.DB.QueryRowContext(c,
		"SELECT id, name, email FROM users WHERE id = $1",
		article.UserID,
	).Scan(&user.ID, &user.Name, &user.Email)

	if userErr != nil {
		log.Printf("Error fetching user for embedding: %v", userErr)
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Article updated successfully",
			"data":    article,
		})
		return
	}

	article.User = user

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Article updated successfully",
		"data":    article,
	})
}

func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	id := c.Param("id")

	var exists bool
	err := h.DB.QueryRowContext(c, "SELECT EXISTS(SELECT 1 FROM articles WHERE id = $1)", id).Scan(&exists)
	if err != nil {
		log.Printf("Delete check error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to check article",
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Article not found",
		})
		return
	}

	_, err = h.DB.ExecContext(c, "DELETE FROM articles WHERE id = $1", id)
	if err != nil {
		log.Printf("Delete error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Failed to delete article",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Article deleted successfully",
	})
}
