package post

import (
	"fmt"
	"redditclone/internal/domain"
	"sync"
	"time"

	"github.com/google/uuid"
)

type PostRepository interface {
	GetAll() ([]domain.Post, error)
	Get(id string) (domain.Post, error)
	GetCategoryAll(category string) ([]domain.Post, error)
	Create(postRequest domain.CreatePostRequest, currentUser domain.ResponseUser) (domain.Post, error)
}

type InMemoryPostRepo struct {
	mu     sync.RWMutex
	posts  []domain.Post
	nextId int
}

func NewInMemoryPostRepo() *InMemoryPostRepo {
	posts := []domain.Post{
		{
			Title:    "The Go programming language",
			Category: "programming",
			Type:     "link",
			LinkPostContent: &domain.LinkPostContent{
				URL: "https://go.dev/",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439001",
				Username: "alice",
			},
			Score: 15,
			Votes: []domain.Vote{
				{User: "507f1f77bcf86cd799439001", Vote: 1},
				{User: "507f1f77bcf86cd799439002", Vote: 1},
			},
			Comments: []domain.Comment{
				{
					ID:      "507f1f77bcf86cd799439101",
					Author:  domain.ResponseUser{ID: "507f1f77bcf86cd799439002", Username: "bob"},
					Body:    "Best language for backend services.",
					Created: "2026-11-02T10:15:00Z",
				},
			},
			Created:          "2026-11-02T10:00:00Z",
			Views:            120,
			UpvotePercentage: 100,
		},
		{
			Title:    "What are your favorite resources for learning Go?",
			Category: "programming",
			Type:     "text",
			TextPostContent: &domain.TextPostContent{
				Text: "I started learning Go recently. Looking for good books, courses, or open-source projects to read.",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439002",
				Username: "bob",
			},
			Score: 8,
			Votes: []domain.Vote{
				{User: "507f1f77bcf86cd799439002", Vote: 1},
				{User: "507f1f77bcf86cd799439001", Vote: 1},
				{User: "507f1f77bcf86cd799439003", Vote: -1},
			},
			Comments: []domain.Comment{
				{
					ID:      "507f1f77bcf86cd799439102",
					Author:  domain.ResponseUser{ID: "507f1f77bcf86cd799439001", Username: "alice"},
					Body:    "Check out 'Go by Example' and the official Effective Go guide.",
					Created: "2026-11-03T15:00:00Z",
				},
				{
					ID:      "507f1f77bcf86cd799439103",
					Author:  domain.ResponseUser{ID: "507f1f77bcf86cd799439004", Username: "charlie"},
					Body:    "Reading the standard library (net/http, io, sync) helped me the most.",
					Created: "2026-11-03T16:20:00Z",
				},
			},
			Created:          "2026-11-03T14:30:00Z",
			Views:            85,
			UpvotePercentage: 67,
		},
		{
			Title:    "New breakthrough in fusion energy announced",
			Category: "news",
			Type:     "link",
			LinkPostContent: &domain.LinkPostContent{
				URL: "https://www.nature.com/",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439003",
				Username: "charlie",
			},
			Score: 42,
			Votes: []domain.Vote{
				{User: "507f1f77bcf86cd799439003", Vote: 1},
			},
			Comments:         []domain.Comment{},
			Created:          "2026-11-05T08:45:00Z",
			Views:            310,
			UpvotePercentage: 100,
		},
		{
			Title:    "Why do programmers prefer dark mode?",
			Category: "funny",
			Type:     "text",
			TextPostContent: &domain.TextPostContent{
				Text: "Because light attracts bugs!",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439004",
				Username: "dave",
			},
			Score: 0,
			Votes: []domain.Vote{
				{User: "507f1f77bcf86cd799439004", Vote: 1},
				{User: "507f1f77bcf86cd799439001", Vote: -1},
			},
			Comments:         []domain.Comment{},
			Created:          "2026-11-06T19:10:00Z",
			Views:            54,
			UpvotePercentage: 50,
		},
		{
			Title:    "Lo-fi beats to code and debug to",
			Category: "music",
			Type:     "link",
			LinkPostContent: &domain.LinkPostContent{
				URL: "https://www.youtube.com/watch?v=jfKfPfyJRdk",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439001",
				Username: "alice",
			},
			Score: 27,
			Votes: []domain.Vote{
				{User: "507f1f77bcf86cd799439001", Vote: 1},
			},
			Comments: []domain.Comment{
				{
					ID:      "507f1f77bcf86cd799439104",
					Author:  domain.ResponseUser{ID: "507f1f77bcf86cd799439002", Username: "bob"},
					Body:    "Classic.",
					Created: "2026-11-07T21:05:00Z",
				},
			},
			Created:          "2026-11-07T20:00:00Z",
			Views:            190,
			UpvotePercentage: 100,
		},
		{
			Title:    "How a CPU executes instructions under the hood",
			Category: "videos",
			Type:     "link",
			LinkPostContent: &domain.LinkPostContent{
				URL: "https://www.youtube.com/",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439005",
				Username: "eve",
			},
			Score:            33,
			Votes:            []domain.Vote{},
			Comments:         []domain.Comment{},
			Created:          "2026-11-08T12:00:00Z",
			Views:            412,
			UpvotePercentage: 0,
		},
		{
			Title:    "Minimalist techwear trends in 2026",
			Category: "fashion",
			Type:     "text",
			TextPostContent: &domain.TextPostContent{
				Text: "Waterproof shells, modular bags, and monochrome palettes are dominating street style this season.",
			},
			Author: domain.ResponseUser{
				ID:       "507f1f77bcf86cd799439005",
				Username: "eve",
			},
			Score: -2,
			Votes: []domain.Vote{
				{User: "507f1f77bcf86cd799439002", Vote: -1},
				{User: "507f1f77bcf86cd799439003", Vote: -1},
			},
			Comments: []domain.Comment{
				{
					ID:      "507f1f77bcf86cd799439105",
					Author:  domain.ResponseUser{ID: "507f1f77bcf86cd799439004", Username: "dave"},
					Body:    "Hoodie and jeans is peak fashion anyway.",
					Created: "2026-11-09T09:30:00Z",
				},
			},
			Created:          "2026-11-09T09:00:00Z",
			Views:            67,
			UpvotePercentage: 0,
		},
	}

	for i := range posts {
		posts[i].ID = getNewId()
	}

	return &InMemoryPostRepo{
		posts: posts,
	}
}

func getNewId() string {
	return uuid.New().String()
}

func (r *InMemoryPostRepo) GetCategoryAll(category string) ([]domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Post, 0, len(r.posts))

	for _, post := range r.posts {
		if post.Category == category {
			result = append(result, post)
		}
	}

	return result, nil
}

func (r *InMemoryPostRepo) GetAll() ([]domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Post, len(r.posts))
	copy(result, r.posts)
	return result, nil
}

func (r *InMemoryPostRepo) Get(id string) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.posts {
		if r.posts[i].ID == id {
			r.posts[i].Views++
			return r.posts[i], nil
		}
	}

	return domain.Post{}, fmt.Errorf("[PostRepository] No element with such id: %s", id)
}

func (r *InMemoryPostRepo) Create(postRequest domain.CreatePostRequest, currentUser domain.ResponseUser) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	post := domain.Post{
		ID:               getNewId(),
		Title:            postRequest.Title,
		Category:         postRequest.Category,
		Type:             postRequest.Type,
		Votes:            []domain.Vote{{User: currentUser.ID, Vote: 1}},
		Comments:         make([]domain.Comment, 0),
		Author:           currentUser,
		Created:          time.Now().UTC().Format(time.RFC3339),
		Views:            0,
		Score:            1,
		UpvotePercentage: 100,
	}

	switch postRequest.Type {
	case "link":
		post.LinkPostContent = &domain.LinkPostContent{
			URL: postRequest.URL,
		}
	case "text":
		post.TextPostContent = &domain.TextPostContent{
			Text: postRequest.Text,
		}
	}

	r.posts = append(r.posts, post)

	return post, nil
}
