package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	pageSize     = 50
	queryTimeout = 3 * time.Second
	chirpColumns = `c.id, c.text, c.author_id, c.created_at, c.updated_at,
		a.id, a.username, a.created_at, a.updated_at`
)

type author struct {
	ID        uint64     `json:"id"`
	Username  string     `json:"username"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

type chirp struct {
	ID        uint64     `json:"id"`
	Text      string     `json:"text"`
	AuthorID  uint64     `json:"author_id"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	Author    author     `json:"author"`
}

type chirpPage struct {
	Count    int64   `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []chirp `json:"results"`
}

type errorResponse struct {
	Detail string `json:"detail"`
}

type scanner interface{ Scan(dest ...any) error }

type handlers struct{ db *sql.DB }

func scanChirp(row scanner) (chirp, error) {
	var c chirp
	err := row.Scan(&c.ID, &c.Text, &c.AuthorID, &c.CreatedAt, &c.UpdatedAt,
		&c.Author.ID, &c.Author.Username, &c.Author.CreatedAt, &c.Author.UpdatedAt)
	return c, err
}

func (h *handlers) list(c *gin.Context) {
	pageParam := c.Query("page")
	if pageParam == "" {
		pageParam = "1"
	}
	page, err := strconv.Atoi(pageParam)
	maxInt := int(^uint(0) >> 1)
	if err != nil || page < 1 || page-1 > maxInt/pageSize {
		c.JSON(http.StatusBadRequest, errorResponse{Detail: "Page must be a positive integer within range."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	var count int64
	if err := h.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM chirps").Scan(&count); err != nil {
		databaseError(c, err)
		return
	}
	lastPage := int64(1)
	if count > 0 {
		lastPage = (count-1)/pageSize + 1
	}
	if int64(page) > lastPage {
		c.JSON(http.StatusNotFound, errorResponse{Detail: "Invalid page."})
		return
	}

	rows, err := h.db.QueryContext(ctx, "SELECT "+chirpColumns+
		" FROM chirps c INNER JOIN authors a ON a.id = c.author_id ORDER BY c.id DESC LIMIT ? OFFSET ?",
		pageSize, (page-1)*pageSize)
	if err != nil {
		databaseError(c, err)
		return
	}
	defer rows.Close()

	response := chirpPage{Count: count, Results: make([]chirp, 0, pageSize)}
	for rows.Next() {
		row, err := scanChirp(rows)
		if err != nil {
			databaseError(c, err)
			return
		}
		response.Results = append(response.Results, row)
	}
	if err := rows.Err(); err != nil {
		databaseError(c, err)
		return
	}
	if int64(page) < lastPage {
		response.Next = pageLink(page + 1)
	}
	if page > 1 {
		response.Previous = pageLink(page - 1)
	}
	c.JSON(http.StatusOK, response)
}

func (h *handlers) show(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, errorResponse{Detail: "Not found."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	row, err := scanChirp(h.db.QueryRowContext(ctx, "SELECT "+chirpColumns+
		" FROM chirps c INNER JOIN authors a ON a.id = c.author_id WHERE c.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, errorResponse{Detail: "Not found."})
		return
	}
	if err != nil {
		databaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, row)
}

func databaseError(c *gin.Context, err error) {
	if errors.Is(c.Request.Context().Err(), context.Canceled) {
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		c.JSON(http.StatusGatewayTimeout, errorResponse{Detail: "Database request timed out."})
		return
	}
	log.Printf("database request failed: %v", err)
	c.JSON(http.StatusInternalServerError, errorResponse{Detail: "Internal server error."})
}

func pageLink(page int) *string {
	link := "/api/v1/chirps?page=" + strconv.Itoa(page)
	return &link
}
