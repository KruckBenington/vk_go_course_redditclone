package post

import "redditclone/internal/domain"

type PostService struct {
	repo PostRepository
}

func NewPostService() *PostService {
	return &PostService{repo: NewInMemoryPostRepo()}
}

func (s *PostService) GetAllByCategory(category string) ([]domain.Post, error) {
	return s.repo.GetCategoryAll(category)
}

func (s *PostService) GetAll() ([]domain.Post, error) {
	return s.repo.GetAll()
}

func (s *PostService) Get(id string) (domain.Post, error) {
	return s.repo.Get(id)
}

func (s *PostService) AddPost(postRequest domain.CreatePostRequest, currentUser domain.ResponseUser) (domain.Post, error) {
	if (postRequest.Type == "link" && len(postRequest.URL) == 0) || (postRequest.Type == "text" && len(postRequest.Text) == 0) {
		return domain.Post{}, ErrWrongPostFields
	}

	post, err := s.repo.Create(postRequest, currentUser)
	if err != nil {
		return domain.Post{}, err
	}

	return post, nil
}
