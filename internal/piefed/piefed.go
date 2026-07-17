// Package piefed reads posts from a PieFed (Lemmy-compatible) instance and
// selects a random image post.
//
// PieFed exposes a Lemmy-compatible API under /api/alpha. We use the
// /api/alpha/post/list endpoint to read posts from a community, then filter
// for non-NSFW image posts and pick one at random.
package piefed

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MaxPageSize is the per-page cap enforced by Lemmy-compatible APIs.
const MaxPageSize = 50

const requestTimeout = 20 * time.Second

var imageExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp"}

// Post is a single community post relevant to this service.
type Post struct {
	ID       int
	Title    string
	URL      string
	Author   string
	NSFW     bool
	PostType string
	APID     string
	Score    int
}

// IsImage reports whether this post points at an image we can render in a card.
func (p Post) IsImage() bool {
	if p.URL == "" {
		return false
	}
	if strings.EqualFold(p.PostType, "image") {
		return true
	}
	parsed, err := url.Parse(p.URL)
	if err != nil {
		return false
	}
	path := strings.ToLower(parsed.Path)
	for _, ext := range imageExtensions {
		if strings.HasSuffix(path, ext) {
			return true
		}
	}
	return false
}

// Client reads posts from a PieFed (Lemmy-compatible) instance.
type Client struct {
	instance string
	http     *http.Client
}

// NewClient creates a Client for the given instance base URL. If httpClient is
// nil, a default client with a timeout is used.
func NewClient(instance string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}
	return &Client{
		instance: strings.TrimRight(instance, "/"),
		http:     httpClient,
	}
}

// apiResponse mirrors the relevant subset of the post/list response.
type apiResponse struct {
	Posts []struct {
		Post struct {
			ID       int    `json:"id"`
			Title    string `json:"title"`
			URL      string `json:"url"`
			NSFW     bool   `json:"nsfw"`
			PostType string `json:"post_type"`
			APID     string `json:"ap_id"`
		} `json:"post"`
		Creator struct {
			UserName string `json:"user_name"`
		} `json:"creator"`
		Counts struct {
			Score int `json:"score"`
		} `json:"counts"`
	} `json:"posts"`
}

// FetchPosts fetches up to limit posts from community, paging as needed.
func (c *Client) FetchPosts(ctx context.Context, community, sort string, limit int) ([]Post, error) {
	endpoint := c.instance + "/api/alpha/post/list"
	var collected []Post
	page := 1

	for len(collected) < limit {
		pageSize := MaxPageSize
		if remaining := limit - len(collected); remaining < pageSize {
			pageSize = remaining
		}

		params := url.Values{}
		params.Set("community_name", community)
		params.Set("sort", sort)
		params.Set("limit", strconv.Itoa(pageSize))
		params.Set("page", strconv.Itoa(page))

		reqURL := endpoint + "?" + params.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to build request for %s: %w", endpoint, err)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch posts from %s: %w", endpoint, err)
		}

		payload, err := decodeResponse(resp)
		if err != nil {
			return nil, err
		}

		if len(payload.Posts) == 0 {
			break
		}

		for _, raw := range payload.Posts {
			collected = append(collected, Post{
				ID:       raw.Post.ID,
				Title:    raw.Post.Title,
				URL:      raw.Post.URL,
				Author:   raw.Creator.UserName,
				NSFW:     raw.Post.NSFW,
				PostType: raw.Post.PostType,
				APID:     raw.Post.APID,
				Score:    raw.Counts.Score,
			})
		}

		page++
	}

	if len(collected) > limit {
		collected = collected[:limit]
	}
	return collected, nil
}

func decodeResponse(resp *http.Response) (apiResponse, error) {
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return apiResponse{}, fmt.Errorf("unexpected status %d from PieFed API", resp.StatusCode)
	}

	var payload apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return apiResponse{}, fmt.Errorf("failed to decode PieFed response: %w", err)
	}
	return payload, nil
}

// SelectRandomImage picks a random non-NSFW image post from posts. rng may be
// nil, in which case a default source is used. Returns an error if no suitable
// post is available.
func SelectRandomImage(posts []Post, rng *rand.Rand) (Post, error) {
	var candidates []Post
	for _, p := range posts {
		if p.IsImage() && !p.NSFW {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return Post{}, fmt.Errorf("no non-NSFW image posts found in the fetched page")
	}
	var idx int
	if rng != nil {
		idx = rng.Intn(len(candidates))
	} else {
		idx = rand.Intn(len(candidates))
	}
	return candidates[idx], nil
}

// SelectBestImage picks the highest-scoring non-NSFW image post from posts.
// Returns an error if no suitable post is available.
func SelectBestImage(posts []Post) (Post, error) {
	return SelectBestImageExcluding(posts, nil)
}

// SelectBestImageExcluding picks the highest-scoring non-NSFW image post from
// posts, skipping any post whose ID is present in exclude. exclude may be nil.
// Returns an error if no suitable post is available.
func SelectBestImageExcluding(posts []Post, exclude map[int]bool) (Post, error) {
	var best Post
	found := false
	for _, p := range posts {
		if !p.IsImage() || p.NSFW || exclude[p.ID] {
			continue
		}
		if !found || p.Score > best.Score {
			best = p
			found = true
		}
	}
	if !found {
		return Post{}, fmt.Errorf("no non-NSFW image posts found in the fetched page")
	}
	return best, nil
}
