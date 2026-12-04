package domain

type Post struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	*TextPostContent
	*LinkPostContent
	Author           ResponseUser `json:"author"`
	Score            int          `json:"score"`
	Votes            []Vote       `json:"votes"`
	Comments         []Comment    `json:"comments"`
	Created          string       `json:"created"`
	Views            int          `json:"views"`
	UpvotePercentage int          `json:"upvotePercentage"`
}

type LinkPostContent struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type TextPostContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Vote struct {
	User string `json:"user"`
	Vote int    `json:"vote"`
}

type Comment struct {
	ID      string       `json:"id"`
	Author  ResponseUser `json:"author"`
	Body    string       `json:"body"`
	Created string       `json:"created"`
}

type CreatePostRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Type     string `json:"type"`
	URL      string `json:"url,omitempty"`
	Text     string `json:"text,omitempty"`
}
