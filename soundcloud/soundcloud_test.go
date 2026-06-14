package soundcloud_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/soundcloud-cli/soundcloud"
)

// hydrationPage builds a fake SoundCloud HTML page with __sc_hydration containing items.
func hydrationPage(items []map[string]any) string {
	data, _ := json.Marshal(items)
	return fmt.Sprintf(`<html><script>window.__sc_hydration = %s;</script></html>`, data)
}

func newTestClient(ts *httptest.Server, apiTS *httptest.Server) *soundcloud.Client {
	cfg := soundcloud.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.APIURL = apiTS.URL
	cfg.Rate = 0
	return soundcloud.NewClient(cfg)
}

func TestSearchTracks(t *testing.T) {
	// Track API server
	apiTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/search/tracks") {
			http.NotFound(w, r)
			return
		}
		resp := map[string]any{
			"collection": []map[string]any{
				{
					"id":             123,
					"title":          "Test Track",
					"permalink_url":  "https://soundcloud.com/test/test-track",
					"genre":          "Electronic",
					"duration":       180000,
					"likes_count":    1000,
					"playback_count": 50000,
					"reposts_count":  200,
					"created_at":     "2023-01-15T12:00:00Z",
					"user":           map[string]any{"username": "testartist"},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer apiTS.Close()

	// Web page server serving hydration with client_id
	pageTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := hydrationPage([]map[string]any{
			{"hydratable": "apiClient", "data": map[string]any{"id": "testclientid123"}},
		})
		fmt.Fprint(w, page)
	}))
	defer pageTS.Close()

	c := newTestClient(pageTS, apiTS)
	tracks, err := c.SearchTracks(context.Background(), "electronic", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("got %d tracks, want 1", len(tracks))
	}
	if tracks[0].Title != "Test Track" {
		t.Errorf("title = %q, want 'Test Track'", tracks[0].Title)
	}
	if tracks[0].Artist != "testartist" {
		t.Errorf("artist = %q, want 'testartist'", tracks[0].Artist)
	}
}

func TestUserProfile(t *testing.T) {
	apiTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer apiTS.Close()

	pageTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := hydrationPage([]map[string]any{
			{"hydratable": "apiClient", "data": map[string]any{"id": "testclientid"}},
			{
				"hydratable": "user",
				"data": map[string]any{
					"id":               456,
					"username":         "testuser",
					"full_name":        "Test User",
					"city":             "NYC",
					"country_code":     "US",
					"followers_count":  5000,
					"followings_count": 100,
					"track_count":      50,
					"permalink_url":    "https://soundcloud.com/testuser",
				},
			},
		})
		fmt.Fprint(w, page)
	}))
	defer pageTS.Close()

	c := newTestClient(pageTS, apiTS)
	user, err := c.UserProfile(context.Background(), "testuser")
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != "testuser" {
		t.Errorf("username = %q, want 'testuser'", user.Username)
	}
	if user.Followers != 5000 {
		t.Errorf("followers = %d, want 5000", user.Followers)
	}
}
