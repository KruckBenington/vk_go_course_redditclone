package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"strings"
)

const (
	staticDir = "./static"
)

func getMainMux() http.Handler {
	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		log.Fatal("JWT_SECRET is not set")
	}

	postService := post.NewPostService()
	postHandler := post.NewPostHandler(postService)

	userService := user.NewUserService(secret)
	userHandler := user.NewUserHandler(userService)

	mux := staticMux()
	authMW := middleware.NewAuthMW(userService)

	mux.Handle("/api/", http.StripPrefix("/api", apiMux(postHandler, userHandler, authMW)))

	return mux
}

func staticMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/favicon.ico")
	})
	mux.HandleFunc("GET /manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/manifest.json")
	})

	allowedRightRoutes := map[string]bool{
		"/":              true,
		"/login":         true,
		"/signup":        true,
		"/a/music":       true,
		"/a/funny":       true,
		"/a/videos":      true,
		"/a/programming": true,
		"/a/news":        true,
		"/a/fashion":     true,
	}

	allowedPrefixRoutes := map[string]bool{
		"/a/music":       true,
		"/a/funny":       true,
		"/a/videos":      true,
		"/a/programming": true,
		"/a/news":        true,
		"/a/fashion":     true,
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		for path, allowed := range allowedRightRoutes {
			if allowed && strings.EqualFold(r.URL.Path, path) {
				http.ServeFile(w, r, filepath.Join(staticDir, "html", "index.html"))
				return
			}
		}

		for path, allowed := range allowedPrefixRoutes {
			if allowed && strings.HasPrefix(r.URL.Path, path) {
				http.ServeFile(w, r, filepath.Join(staticDir, "html", "index.html"))
				return
			}
		}

		http.NotFound(w, r)
		return
	})

	return mux
}

func apiMux(postHandler *post.PostHandler, userHandler *user.UserHandler, authMW *middleware.AuthMW) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /posts/{$}", postHandler.GetAllPostsHandler)
	mux.HandleFunc("GET /posts", postHandler.GetAllPostsHandler)
	mux.HandleFunc("GET /posts/{category}", postHandler.GetAllCategoryPostsHandler)
	mux.HandleFunc("GET /post/{postId}", postHandler.GetPostByIdHandler)

	mux.HandleFunc("POST /register/{$}", userHandler.RegisterUser)
	mux.HandleFunc("POST /register", userHandler.RegisterUser)
	mux.HandleFunc("POST /login", userHandler.LoginUser)
	mux.HandleFunc("POST /login/{$}", userHandler.LoginUser)

	mux.HandleFunc("POST /posts", authMW.WithAuthorization(postHandler.AddPost))
	mux.HandleFunc("POST /posts/{$}", authMW.WithAuthorization(postHandler.AddPost))
	return mux
}
