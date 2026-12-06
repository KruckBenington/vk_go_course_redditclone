package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"redditclone/internal/domain"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	defaultLocalURL = "http://localhost:8080"
)

var (
	ErrTesting = errors.New("testing error")
)

type TestCase interface {
	Test()
}

type StatusCodeTestCase struct {
	name           string
	path           string
	expectedStatus int
}

func (tc *StatusCodeTestCase) Test(t *testing.T, resp *http.Response) {
	t.Helper()
	if resp.StatusCode != tc.expectedStatus {
		t.Errorf("GET %s: got status %d, expected %d", tc.path, resp.StatusCode, tc.expectedStatus)
	}
}

func isServerAvailable(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return false
	}

	conn, err := net.DialTimeout("tcp", u.Host, 100*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func getBaseURLAndClient(t *testing.T) (string, *http.Client) {
	t.Helper()

	if isServerAvailable(defaultLocalURL) {
		t.Logf("Using running local server: %s", defaultLocalURL)
		return defaultLocalURL, &http.Client{Timeout: 5 * time.Second}
	}

	if envURL := os.Getenv("TEST_SERVER_URL"); envURL != "" {
		if isServerAvailable(envURL) {
			t.Logf("Using server from TEST_SERVER_URL: %s", envURL)
			return envURL, &http.Client{Timeout: 5 * time.Second}
		}
		t.Logf("TEST_SERVER_URL (%s) is set, but unreachable — falling back to httptest", envURL)
	}

	ts := httptest.NewServer(getMainMux())
	t.Cleanup(ts.Close)
	t.Logf("Using embedded httptest server: %s", ts.URL)

	return ts.URL, ts.Client()
}

func doGetRequest(t *testing.T, url string, client *http.Client) *http.Response {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("failed to send GET request to %s: %v", url, err)
	}
	t.Cleanup(func() { resp.Body.Close() })

	return resp
}

func doPostRequest(t *testing.T, url string, client *http.Client, data []byte) *http.Response {
	t.Helper()
	resp, err := client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("failed to send POST request to %s: %v", url, err)
	}
	t.Cleanup(func() { resp.Body.Close() })

	return resp
}

func startRouteStatusCodeTestCase(t *testing.T, testCases []StatusCodeTestCase) {
	baseURL, client := getBaseURLAndClient(t)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp := doGetRequest(t, baseURL+tc.path, client)
			tc.Test(t, resp)
		})
	}
}

func TestGetMainRouteStatus(t *testing.T) {
	testCases := []StatusCodeTestCase{
		{
			name:           "root without trailing slash",
			path:           "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "root with trailing slash",
			path:           "/",
			expectedStatus: http.StatusOK,
		},
	}

	startRouteStatusCodeTestCase(t, testCases)
}

func TestGetWrongRoutesStatus(t *testing.T) {
	testCases := []StatusCodeTestCase{
		{
			name:           "only numbers",
			path:           "/123123123",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "only rand characters",
			path:           "/sdfsdfdsfsdfdsf",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "login with postfix",
			path:           "/login/cool",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "register with postfix",
			path:           "/register/cool",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "posts without api prefix",
			path:           "/posts",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "api root without resource",
			path:           "/api",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "posts with invalid subpath",
			path:           "/api/posts/category/extra/path",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "non-existent post id",
			path:           "/api/post/99999999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid post id format",
			path:           "/api/post/invalid-id-!@#",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "single post route without id",
			path:           "/api/post/",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "wrong pluralization for single post",
			path:           "/api/posts/id/1",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "non-existent user posts route",
			path:           "/api/user/",
			expectedStatus: http.StatusNotFound,
		},
	}

	startRouteStatusCodeTestCase(t, testCases)
}

func validatePost(t *testing.T, post domain.Post) {
	t.Helper()

	err := checkID(post.ID)
	if err != nil {
		t.Fatalf("invalid post ID %q: %v", post.ID, err)
	}

	if len(post.Title) < 1 || len(post.Title) > 100 {
		t.Fatalf("invalid post title length %d: %q", len(post.Title), post.Title)
	}

	if len(post.Category) < 1 {
		t.Fatalf("post category is empty")
	}

	validateUser(t, post.Author)
	validateVotes(t, post.Votes)
	validateComments(t, post.Comments)

	err = checkTimeFormat(post.Created)
	if err != nil {
		t.Fatalf("invalid post created time %q: %v", post.Created, err)
	}

	if post.Views < 0 {
		t.Fatalf("negative post views: %d", post.Views)
	}

	if post.UpvotePercentage < 0 || post.UpvotePercentage > 100 {
		t.Fatalf("invalid post upvotePercentage: %d", post.UpvotePercentage)
	}

	if post.LinkPostContent == nil && post.TextPostContent == nil {
		t.Fatalf("both LinkPostContent and TextPostContent are nil")
	}

	if post.LinkPostContent != nil && post.TextPostContent != nil {
		t.Fatalf("both LinkPostContent and TextPostContent are non-nil")
	}

	if post.LinkPostContent != nil {
		if post.Type != "link" {
			t.Fatalf("unexpected post.Type for LinkPostContent: %q", post.Type)
		}

		//u, err := url.ParseRequestURI(post.LinkPostContent.URL)
		//if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		//	t.Fatalf("invalid LinkPostContent.URL %q: %v", post.LinkPostContent.URL, err)
		//}
	}

	if post.TextPostContent != nil {
		if post.Type != "text" {
			t.Fatalf("unexpected post.Type for TextPostContent: %q", post.Type)
		}

		if len(post.TextPostContent.Text) < 4 {
			t.Fatalf("TextPostContent.Text length is less than 4: %d", len(post.TextPostContent.Text))
		}
	}
}

func validateVotes(t *testing.T, votes []domain.Vote) {
	t.Helper()

	if votes == nil {
		t.Fatalf("votes slice is nil")
	}

	for _, vote := range votes {
		err := checkID(vote.User)
		if err != nil {
			t.Fatalf("invalid vote user ID %q: %v", vote.User, err)
		}

		if !(vote.Vote == -1 || vote.Vote == 1) {
			t.Fatalf("invalid vote value: %d", vote.Vote)
		}

	}
}

func validateComments(t *testing.T, comments []domain.Comment) {
	t.Helper()

	if comments == nil {
		t.Fatalf("comments slice is nil")
	}

	for _, comment := range comments {
		err := checkID(comment.ID)
		if err != nil {
			t.Fatalf("invalid comment ID %q: %v", comment.ID, err)
		}

		validateUser(t, comment.Author)

		bodyLen := len(comment.Body)

		if bodyLen < 1 || bodyLen > 2000 {
			t.Fatalf("invalid comment body length: %d", bodyLen)
		}

		err = checkTimeFormat(comment.Created)
		if err != nil {
			t.Fatalf("invalid comment created time %q: %v", comment.Created, err)
		}
	}
}

func checkTimeFormat(createdTime string) error {
	_, err := time.Parse(time.RFC3339, createdTime)
	if err != nil {
		return ErrTesting
	}

	return nil
}

func checkID(id string) error {
	if len(id) < 1 {
		return ErrTesting
	}

	_, err := strconv.Atoi(id)
	if err == nil {
		return ErrTesting
	}

	return nil
}

func validateUser(t *testing.T, user domain.ResponseUser) {
	t.Helper()

	err := checkID(user.ID)
	if err != nil {
		t.Fatalf("invalid user ID %q: %v", user.ID, err)
	}

	usernameLength := len(user.Username)

	if usernameLength < 1 || usernameLength > 32 {
		t.Fatalf("invalid username length %d: %q", usernameLength, user.Username)
	}

	matched, err := regexp.Match("^[a-zA-Z0-9_-]+$", []byte(user.Username))
	if err != nil || !matched {
		t.Fatalf("invalid username %q: err=%v, matched=%v", user.Username, err, matched)
	}
}

func TestGetPosts(t *testing.T) {
	testCases := []StatusCodeTestCase{
		{
			name:           "all posts without trailing slash",
			path:           "/api/posts",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "all posts with trailing slash",
			path:           "/api/posts/",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "posts filtered by category funny",
			path:           "/api/posts/funny",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "posts filtered by category programming",
			path:           "/api/posts/programming",
			expectedStatus: http.StatusOK,
		},
	}

	baseURL, client := getBaseURLAndClient(t)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp := doGetRequest(t, baseURL+tc.path, client)
			tc.Test(t, resp)

			dec := json.NewDecoder(resp.Body)
			dec.DisallowUnknownFields()

			var posts []domain.Post
			if err := dec.Decode(&posts); err != nil {
				t.Fatalf("GET %s: failed to decode response body as []Post: %v", tc.path, err)
			}

			if posts == nil {
				t.Fatalf("GET %s: decoded posts slice is nil, expected []", tc.path)
			}

			for _, post := range posts {
				validatePost(t, post)
			}
		})
	}
}

func TestGetPostsByUsername(t *testing.T) {
	testCases := []struct {
		name           string
		path           string
		expectedUser   string
		expectedStatus int
	}{
		{
			name:           "existing user alice returns posts sorted newest first",
			path:           "/api/user/alice",
			expectedUser:   "alice",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "existing user eve returns posts",
			path:           "/api/user/eve",
			expectedUser:   "eve",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "non-existent user returns 404",
			path:           "/api/user/coolname",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid characters in username returns 400",
			path:           "/api/user/bad@name!",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "username longer than 32 chars returns 400",
			path:           "/api/user/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			expectedStatus: http.StatusBadRequest,
		},
	}

	baseURL, client := getBaseURLAndClient(t)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			resp := doGetRequest(t, baseURL+tc.path, client)
			if resp.StatusCode != tc.expectedStatus {
				t.Fatalf("GET %s: got status %d, expected %d", tc.path, resp.StatusCode, tc.expectedStatus)
			}

			dec := json.NewDecoder(resp.Body)
			dec.DisallowUnknownFields()

			if tc.expectedStatus == http.StatusOK {
				var posts []domain.Post
				if err := dec.Decode(&posts); err != nil {
					t.Fatalf("GET %s: failed to decode response as []Post: %v", tc.path, err)
				}

				if posts == nil {
					t.Fatalf("GET %s: got null instead of []", tc.path)
				}

				for i, post := range posts {
					validatePost(t, post)

					if post.Author.Username != tc.expectedUser {
						t.Fatalf("GET %s: post[%d] author is %q, expected %q", tc.path, i, post.Author.Username, tc.expectedUser)
					}

					if i > 0 {
						prevTime, _ := time.Parse(time.RFC3339, posts[i-1].Created)
						currTime, _ := time.Parse(time.RFC3339, post.Created)
						if currTime.After(prevTime) {
							t.Fatalf("GET %s: posts not sorted newest first (post[%d]=%s > post[%d]=%s)", tc.path, i, post.Created, i-1, posts[i-1].Created)
						}
					}
				}
				return
			}

			var jsonError domain.JSONError
			if err := dec.Decode(&jsonError); err != nil {
				t.Fatalf("GET %s: failed to decode error body: %v", tc.path, err)
			}

			if jsonError.Message == "" {
				t.Fatalf("GET %s: expected non-empty error message", tc.path)
			}
		})
	}
}

func validateJwtToken(t *testing.T, authResponse domain.AuthentificationResponse, expectedUsername string) {
	t.Helper()

	if len(authResponse.Token) < 1 {
		t.Fatalf("JWT token is empty")
	}

	tokenParts := strings.Split(authResponse.Token, ".")

	if len(tokenParts) != 3 {
		t.Fatalf("invalid JWT format: expected 3 parts, got %d", len(tokenParts))
	}

	if len(tokenParts[0]) == 0 || len(tokenParts[1]) == 0 || len(tokenParts[2]) == 0 {
		t.Fatalf("invalid JWT format: one of token parts is empty")
	}

	stdEnc := base64.RawURLEncoding

	decodeData, err := stdEnc.DecodeString(tokenParts[1])
	if err != nil {
		t.Fatalf("failed to decode JWT payload: %v", err)
	}

	dec := json.NewDecoder(bytes.NewReader(decodeData))
	dec.DisallowUnknownFields()

	var claims domain.JwtClaims
	if err = dec.Decode(&claims); err != nil {
		t.Fatalf("failed to decode JWT claims: %v", err)
	}

	validateUser(t, claims.User)

	if claims.User.Username != expectedUsername {
		t.Fatalf("JWT user.username = %q, expected %q", claims.User.Username, expectedUsername)
	}

	if claims.IssuedAt.Unix() <= 0 || claims.ExpiresAt.Unix() <= claims.IssuedAt.Unix() {
		t.Fatalf("invalid JWT timestamps: iat=%v, exp=%v", claims.ExpiresAt, claims.IssuedAt)
	}
}

func TestRegister(t *testing.T) {
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	validUser := "newuser_" + suffix

	testCases := []struct {
		name           string
		path           string
		expectedStatus int
		credentialsOpt any
	}{
		{
			name:           "successful registration returns 201 and valid JWT",
			path:           "/api/register",
			credentialsOpt: domain.Credentials{Username: validUser, Password: "strong-password-123"},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "duplicate username returns 422",
			path:           "/api/register",
			credentialsOpt: domain.Credentials{Username: validUser, Password: "strong-password-123"},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "duplicate username case-insensitive returns 422",
			path:           "/api/register",
			credentialsOpt: domain.Credentials{Username: strings.ToUpper(validUser), Password: "strong-password-123"},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "password shorter than 8 chars returns 422",
			path:           "/api/register",
			credentialsOpt: domain.Credentials{Username: "shortpass_" + suffix, Password: "1234567"},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "invalid username characters returns 422",
			path:           "/api/register",
			credentialsOpt: domain.Credentials{Username: "bad@user!", Password: "strong-password-123"},
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "malformed JSON body returns 400",
			path:           "/api/register",
			credentialsOpt: []byte(`{"username": "broken`),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "empty body returns 400",
			path:           "/api/register",
			credentialsOpt: []byte(``),
			expectedStatus: http.StatusBadRequest,
		},
	}

	baseURL, client := getBaseURLAndClient(t)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			credData, isTypeOk := tc.credentialsOpt.(domain.Credentials)

			data, err := json.Marshal(tc.credentialsOpt)
			if err != nil {
				t.Fatalf("POST %s: failed to marshal request body: %v", tc.path, err)
			}

			resp := doPostRequest(t, baseURL+tc.path, client, data)
			if resp.StatusCode != tc.expectedStatus {
				t.Fatalf("POST %s: got status %d, expected %d", tc.path, resp.StatusCode, tc.expectedStatus)
			}

			if !isTypeOk {
				t.Fatalf("POST %s: unexpected credentialsOpt type %T", tc.path, tc.credentialsOpt)
			}

			dec := json.NewDecoder(resp.Body)
			dec.DisallowUnknownFields()

			switch resp.StatusCode {
			case http.StatusCreated:
				var authResponse domain.AuthentificationResponse
				err = dec.Decode(&authResponse)
				if err != nil {
					t.Fatalf("POST %s: failed to decode auth response: %v", tc.path, err)
				}

				validateJwtToken(t, authResponse, credData.Username)

			case http.StatusBadRequest:
				var jsonError domain.JSONError
				err = dec.Decode(&jsonError)
				if err != nil {
					t.Fatalf("POST %s: failed to decode bad request error: %v", tc.path, err)
				}

				if jsonError.Message == "" {
					t.Fatalf("POST %s: expected non-empty error message", tc.path)
				}

			case http.StatusUnprocessableEntity:
				var validationError domain.ValidationError
				err = dec.Decode(&validationError)
				if err != nil {
					t.Fatalf("POST %s: failed to decode validation error: %v", tc.path, err)
				}

				if len(validationError.Errors) == 0 {
					t.Fatalf("POST %s: expected non-empty errors array for 422", tc.path)
				}

				for _, e := range validationError.Errors {
					if e.Param == "" || e.Msg == "" {
						t.Fatalf("POST %s: validation error item missing param or msg: %+v", tc.path, e)
					}
				}
			}

		})
	}
}
