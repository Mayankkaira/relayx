package endpoint

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EndpointRequest struct {
	URL        string   `json:"url"`
	EventTypes []string `json:"event_types"`
}

type Response struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	Secret     string    `json:"secret"`
	EventTypes []string  `json:"event_types"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type ResponseList struct {
	ID         string    `json:"id"`
	URL        string    `json:"url"`
	EventTypes []string  `json:"event_types"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func generateSecret() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func validator(requrl string) (string, error) {
	parsedurl, err := url.Parse(requrl)
	if err != nil {
		return "", fmt.Errorf("url parse err %w", err)
	}
	if (parsedurl.Scheme != "http" && parsedurl.Scheme != "https") || parsedurl.Host == "" {
		return "", fmt.Errorf("invalid url %q", requrl)
	}
	return parsedurl.String(), nil
}

func Create(pool *pgxpool.Pool, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)
		var req EndpointRequest
		err := decoder.Decode(&req)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		validurl, err := validator(req.URL)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.EventTypes == nil {
			req.EventTypes = []string{}
		}
		secret, err := generateSecret()
		if err != nil {
			logger.Error("fail to generate secret", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var resp Response
		query := `INSERT INTO endpoints (url, secret, event_types) VALUES ($1, $2, $3) RETURNING id, url, secret, event_types, is_active, created_at, updated_at`
		err = pool.QueryRow(r.Context(), query, validurl, secret, req.EventTypes).Scan(&resp.ID, &resp.URL, &resp.Secret, &resp.EventTypes, &resp.IsActive, &resp.CreatedAt, &resp.UpdatedAt)
		if err != nil {
			logger.Error("queryrow error", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}
}

func List(pool *pgxpool.Pool, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := `SELECT id,url,event_types,is_active,created_at,updated_at from endpoints order by created_at desc`
		hooks := make([]ResponseList, 0)
		rows, err := pool.Query(r.Context(), query)
		if err != nil {
			logger.Error("query error", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var resp ResponseList
			err := rows.Scan(&resp.ID, &resp.URL, &resp.EventTypes, &resp.IsActive, &resp.CreatedAt, &resp.UpdatedAt)
			if err != nil {
				logger.Error("rowscan error", "err", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			hooks = append(hooks, resp)
		}
		if err := rows.Err(); err != nil {
			logger.Error("row iteration error", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(hooks)
		if err != nil {
			logger.Error("encoding error", "err", err)
		}
	}
}
