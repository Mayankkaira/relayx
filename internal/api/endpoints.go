package endpoint

import (
	"encoding/json"
	"fmt"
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
	EventTypes []string  `json:"event_type"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"create_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func generateSecret() (string, error) {
	// secret := []byte{}
}

func validator(requrl string) (*url.URL, error) {
	parsedurl, err := url.Parse(requrl)
	if err != nil {
		return nil, fmt.Errorf("url parse err %w", err)
	}
	if (parsedurl.Scheme != "http" && parsedurl.Scheme != "https") || parsedurl.Host == "" {
		return nil, fmt.Errorf("invalid url %q", requrl)
	}
	return parsedurl, nil
}

func Endpoints(pool *pgxpool.Pool) http.HandlerFunc {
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
		var resp Response
		query := `INSERT INTO endpoints (url, secret, event_types) VALUES ($1, $2, $3) RETURNING id, url, secret, event_types, is_active, created_at, updated_at`
		pool.QueryRow(r.Context(), query, validurl, secret, req.EventTypes).Scan(&resp.ID, &resp.URL, &resp.Secret, &resp.EventTypes, &resp.IsActive, &resp.CreatedAt, &resp.UpdatedAt)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}
}
