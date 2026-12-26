package lemmy

import (
	"context"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestPostIsImage(t *testing.T) {
	cases := []struct {
		name string
		post Post
		want bool
	}{
		{"by post type", Post{URL: "https://x/y", PostType: "Image"}, true},
		{"by extension jpg", Post{URL: "https://x/owl.jpg"}, true},
		{"by extension png with query", Post{URL: "https://x/owl.png?foo=bar"}, true},
		{"non-image link", Post{URL: "https://x/article", PostType: "Link"}, false},
		{"empty url", Post{URL: ""}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.post.IsImage(); got != tc.want {
				t.Errorf("IsImage() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSelectRandomImageFiltersNSFWAndNonImage(t *testing.T) {
	posts := []Post{
		{ID: 1, URL: "https://x/owl.jpg"},
		{ID: 2, URL: "https://x/nsfw.jpg", NSFW: true},
		{ID: 3, URL: "https://x/article", PostType: "Link"},
		{ID: 4, URL: "https://x/owl2.png"},
	}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 50; i++ {
		got, err := SelectRandomImage(posts, rng)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != 1 && got.ID != 4 {
			t.Fatalf("selected disallowed post id %d", got.ID)
		}
	}
}

func TestSelectRandomImageNoCandidates(t *testing.T) {
	posts := []Post{
		{ID: 1, URL: "https://x/nsfw.jpg", NSFW: true},
		{ID: 2, URL: "https://x/article", PostType: "Link"},
	}
	if _, err := SelectRandomImage(posts, nil); err == nil {
		t.Fatal("expected error when no candidates")
	}
}

func TestSelectFirstImagePicksFirstEligible(t *testing.T) {
	posts := []Post{
		{ID: 1, URL: "https://x/owl.jpg", Score: 5},
		{ID: 2, URL: "https://x/nsfw.jpg", NSFW: true, Score: 999},
		{ID: 3, URL: "https://x/article", PostType: "Link", Score: 999},
		{ID: 4, URL: "https://x/owl2.png", Score: 42},
	}
	got, err := SelectFirstImage(posts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 1 {
		t.Fatalf("got post id %d, want 1 (first eligible in input order)", got.ID)
	}
}

func TestSelectFirstImageNoCandidates(t *testing.T) {
	posts := []Post{
		{ID: 1, URL: "https://x/nsfw.jpg", NSFW: true},
		{ID: 2, URL: "https://x/article", PostType: "Link"},
	}
	if _, err := SelectFirstImage(posts); err == nil {
		t.Fatal("expected error when no candidates")
	}
}

func TestSelectFirstImageExcludingSkipsExcludedIDs(t *testing.T) {
	posts := []Post{
		{ID: 1, URL: "https://x/owl.jpg", Score: 5},
		{ID: 4, URL: "https://x/owl2.png", Score: 42},
	}
	got, err := SelectFirstImageExcluding(posts, map[int]bool{1: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 4 {
		t.Fatalf("got post id %d, want 4 (id 1 excluded)", got.ID)
	}
}

func TestSelectFirstImageExcludingAllCandidates(t *testing.T) {
	posts := []Post{
		{ID: 1, URL: "https://x/owl.jpg", Score: 5},
		{ID: 4, URL: "https://x/owl2.png", Score: 42},
	}
	if _, err := SelectFirstImageExcluding(posts, map[int]bool{1: true, 4: true}); err == nil {
		t.Fatal("expected error when all candidates excluded")
	}
}

func TestFetchPostsPaginates(t *testing.T) {
	// Server returns 50 posts on page 1, 10 on page 2, then empty.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		w.Header().Set("Content-Type", "application/json")
		var body string
		switch page {
		case "1":
			body = makePostsJSON(0, 50)
		case "2":
			body = makePostsJSON(50, 10)
		default:
			body = `{"posts":[]}`
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	posts, err := client.FetchPosts(context.Background(), "superbowl@lemmy.world", "Hot", 200)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 60 {
		t.Fatalf("got %d posts, want 60", len(posts))
	}
	if posts[0].Title != "post-0" || posts[0].Author != "owl0" {
		t.Errorf("unexpected first post: %+v", posts[0])
	}
}

func TestFetchPostsRespectsLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := r.URL.Query().Get("limit")
		n, _ := strconv.Atoi(limit)
		if _, err := w.Write([]byte(makePostsJSON(0, n))); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	posts, err := client.FetchPosts(context.Background(), "c", "Hot", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 10 {
		t.Fatalf("got %d posts, want 10", len(posts))
	}
}

func TestFetchPostsErrorOnBadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())
	if _, err := client.FetchPosts(context.Background(), "c", "Hot", 10); err == nil {
		t.Fatal("expected error on 500 response")
	}
}

// makePostsJSON builds a post/list response with count posts starting at index start.
func makePostsJSON(start, count int) string {
	out := `{"posts":[`
	for i := 0; i < count; i++ {
		idx := start + i
		if i > 0 {
			out += ","
		}
		out += `{"post":{"id":` + strconv.Itoa(idx) +
			`,"title":"post-` + strconv.Itoa(idx) +
			`","url":"https://example.com/owl` + strconv.Itoa(idx) + `.jpg","nsfw":false,"post_type":"Image","ap_id":"https://x/` + strconv.Itoa(idx) + `"},` +
			`"creator":{"name":"owl` + strconv.Itoa(idx) + `"}}`
	}
	out += `]}`
	return out
}
