// Package soundcloud provides access to SoundCloud tracks, users, and playlists.
package soundcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Config holds client configuration.
type Config struct {
	BaseURL   string
	APIURL    string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://soundcloud.com",
		APIURL:    "https://api-v2.soundcloud.com",
		Rate:      300 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}

// Client fetches data from SoundCloud.
type Client struct {
	cfg      Config
	http     *http.Client
	last     time.Time
	clientID string
}

// NewClient creates a new Client.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

var hydrationRe = regexp.MustCompile(`__sc_hydration\s*=\s*(\[.+?\]);`)

type hydrationItem struct {
	Hydratable string          `json:"hydratable"`
	Data       json.RawMessage `json:"data"`
}

type apiClientData struct {
	ID string `json:"id"`
}

// resolveClientID fetches the client_id by extracting it from the SoundCloud web page.
func (c *Client) resolveClientID(ctx context.Context) error {
	if c.clientID != "" {
		return nil
	}
	data, err := c.fetch(ctx, c.cfg.BaseURL+"/skrillex/bangarang-feat-sirah")
	if err != nil {
		return fmt.Errorf("resolve client_id: %w", err)
	}
	m := hydrationRe.FindSubmatch(data)
	if m == nil {
		return fmt.Errorf("client_id: hydration not found in page")
	}
	var items []hydrationItem
	if err := json.Unmarshal(m[1], &items); err != nil {
		return fmt.Errorf("client_id: parse hydration: %w", err)
	}
	for _, item := range items {
		if item.Hydratable == "apiClient" {
			var ac apiClientData
			if err := json.Unmarshal(item.Data, &ac); err == nil && ac.ID != "" {
				c.clientID = ac.ID
				return nil
			}
		}
	}
	return fmt.Errorf("client_id not found in hydration")
}

func (c *Client) fetch(ctx context.Context, rawURL string) ([]byte, error) {
	if c.cfg.Rate > 0 {
		if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	var body []byte
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		resp, err := c.http.Do(req)
		c.last = time.Now()
		if err != nil {
			if attempt < c.cfg.Retries {
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			return nil, err
		}
		body, err = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			if attempt < c.cfg.Retries {
				time.Sleep(time.Duration(attempt+1) * time.Second)
				continue
			}
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		break
	}
	return body, nil
}

func (c *Client) api(ctx context.Context, path string, params map[string]string) ([]byte, error) {
	if err := c.resolveClientID(ctx); err != nil {
		return nil, err
	}
	u, err := url.Parse(c.cfg.APIURL + path)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("client_id", c.clientID)
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return c.fetch(ctx, u.String())
}

// apiTrack is the raw API track shape.
type apiTrack struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	PermalinkURL  string `json:"permalink_url"`
	Genre         string `json:"genre"`
	Duration      int    `json:"duration"`
	LikesCount    int    `json:"likes_count"`
	PlaybackCount int    `json:"playback_count"`
	RepostsCount  int    `json:"reposts_count"`
	CreatedAt     string `json:"created_at"`
	User          struct {
		Username string `json:"username"`
	} `json:"user"`
}

// apiUser is the raw API user shape.
type apiUser struct {
	ID             int    `json:"id"`
	Username       string `json:"username"`
	FullName       string `json:"full_name"`
	City           string `json:"city"`
	CountryCode    string `json:"country_code"`
	FollowersCount int    `json:"followers_count"`
	FollowingsCount int   `json:"followings_count"`
	TrackCount     int    `json:"track_count"`
	PermalinkURL   string `json:"permalink_url"`
}

// apiPlaylist is the raw API playlist shape.
type apiPlaylist struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	PermalinkURL string `json:"permalink_url"`
	TrackCount   int    `json:"track_count"`
	LikesCount   int   `json:"likes_count"`
	CreatedAt    string `json:"created_at"`
	User         struct {
		Username string `json:"username"`
	} `json:"user"`
}

type searchResponse struct {
	Collection json.RawMessage `json:"collection"`
	NextHref   string          `json:"next_href"`
}

func trackFromAPI(rank int, t apiTrack) Track {
	created := t.CreatedAt
	if len(created) > 10 {
		created = created[:10]
	}
	return Track{
		Rank:      rank,
		ID:        t.ID,
		Title:     t.Title,
		Artist:    t.User.Username,
		Genre:     t.Genre,
		Duration:  t.Duration,
		Likes:     t.LikesCount,
		Plays:     t.PlaybackCount,
		Reposts:   t.RepostsCount,
		CreatedAt: created,
		URL:       t.PermalinkURL,
	}
}

func userFromAPI(rank int, u apiUser) User {
	return User{
		Rank:        rank,
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.FullName,
		City:        u.City,
		Country:     u.CountryCode,
		Followers:   u.FollowersCount,
		Following:   u.FollowingsCount,
		Tracks:      u.TrackCount,
		URL:         u.PermalinkURL,
	}
}

func playlistFromAPI(rank int, p apiPlaylist) Playlist {
	created := p.CreatedAt
	if len(created) > 10 {
		created = created[:10]
	}
	return Playlist{
		Rank:       rank,
		ID:         p.ID,
		Title:      p.Title,
		Artist:     p.User.Username,
		TrackCount: p.TrackCount,
		Likes:      p.LikesCount,
		CreatedAt:  created,
		URL:        p.PermalinkURL,
	}
}

// SearchTracks searches for tracks by query.
func (c *Client) SearchTracks(ctx context.Context, query string, limit int) ([]Track, error) {
	if limit <= 0 {
		limit = 20
	}
	data, err := c.api(ctx, "/search/tracks", map[string]string{
		"q":      query,
		"limit":  fmt.Sprintf("%d", limit),
	})
	if err != nil {
		return nil, fmt.Errorf("search tracks: %w", err)
	}
	var resp searchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse tracks: %w", err)
	}
	var items []apiTrack
	if err := json.Unmarshal(resp.Collection, &items); err != nil {
		return nil, fmt.Errorf("parse tracks collection: %w", err)
	}
	out := make([]Track, 0, len(items))
	for i, t := range items {
		out = append(out, trackFromAPI(i+1, t))
	}
	return out, nil
}

// SearchUsers searches for users by query.
func (c *Client) SearchUsers(ctx context.Context, query string, limit int) ([]User, error) {
	if limit <= 0 {
		limit = 20
	}
	data, err := c.api(ctx, "/search/users", map[string]string{
		"q":     query,
		"limit": fmt.Sprintf("%d", limit),
	})
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	var resp searchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse users: %w", err)
	}
	var items []apiUser
	if err := json.Unmarshal(resp.Collection, &items); err != nil {
		return nil, fmt.Errorf("parse users collection: %w", err)
	}
	out := make([]User, 0, len(items))
	for i, u := range items {
		out = append(out, userFromAPI(i+1, u))
	}
	return out, nil
}

// SearchPlaylists searches for playlists by query.
func (c *Client) SearchPlaylists(ctx context.Context, query string, limit int) ([]Playlist, error) {
	if limit <= 0 {
		limit = 20
	}
	data, err := c.api(ctx, "/search/playlists", map[string]string{
		"q":     query,
		"limit": fmt.Sprintf("%d", limit),
	})
	if err != nil {
		return nil, fmt.Errorf("search playlists: %w", err)
	}
	var resp searchResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse playlists: %w", err)
	}
	var items []apiPlaylist
	if err := json.Unmarshal(resp.Collection, &items); err != nil {
		return nil, fmt.Errorf("parse playlists collection: %w", err)
	}
	out := make([]Playlist, 0, len(items))
	for i, p := range items {
		out = append(out, playlistFromAPI(i+1, p))
	}
	return out, nil
}

// User fetches a single user profile by permalink (e.g. "skrillex").
func (c *Client) UserProfile(ctx context.Context, permalink string) (*User, error) {
	permalink = strings.TrimPrefix(permalink, "/")
	// Get user info via page hydration
	pageData, err := c.fetch(ctx, c.cfg.BaseURL+"/"+permalink)
	if err != nil {
		return nil, fmt.Errorf("user %s: %w", permalink, err)
	}
	m := hydrationRe.FindSubmatch(pageData)
	if m == nil {
		return nil, fmt.Errorf("user %s: hydration not found", permalink)
	}
	var items []hydrationItem
	if err := json.Unmarshal(m[1], &items); err != nil {
		return nil, fmt.Errorf("user %s: parse hydration: %w", permalink, err)
	}
	for _, item := range items {
		if item.Hydratable == "user" {
			var u apiUser
			if err := json.Unmarshal(item.Data, &u); err == nil && u.ID != 0 {
				usr := userFromAPI(1, u)
				return &usr, nil
			}
		}
	}
	return nil, fmt.Errorf("user %s not found", permalink)
}
