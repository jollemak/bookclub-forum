package main

import (
	"log"
	"net/http"
)

var sessionManager *SessionManager

func main() {
	// Initialize the database connection
	InitDatabase()
	defer dbManager.Close()

	// Initialize session manager
	sessionManager = NewSessionManager()

	// File server for static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	// Route for favicon
	http.Handle("/favicon.ico", http.FileServer(http.Dir("static")))

	// Routes
	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/register", RegisterHandler)
	http.HandleFunc("/login", LoginHandler)
	http.HandleFunc("/logout", LogoutHandler)
	http.HandleFunc("/profile", ProfileHandler)
	http.HandleFunc("/post/", PostHandler)
	http.HandleFunc("/comment/", CommentHandler)
	http.HandleFunc("/reply/", handleReplyRoute)
	http.HandleFunc("/createpost", CreatePostHandler)
	http.HandleFunc("/user/", UserProfileHandler)
	http.HandleFunc("/notfound", NotFoundHandler)

	// Start the server
	port := ":8080"
	log.Printf("🦁 Server started at http://localhost%s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

// AuthMiddleware is a middleware that checks if the user is logged-in
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		_, exists := sessionManager.GetSession(cookie.Value)
		if !exists {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	}
}
