package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// HomeHandler handles the home page
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	loggedIn := loggedInCheck(w, r, false)

	if r.URL.Path != "/" {
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}

	var search, category, sortBy string

	switch r.Method {
	case http.MethodGet:
		search = r.URL.Query().Get("search")
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			//http.Error(w, "Invalid form", http.StatusBadRequest)
			RenderErrorPage(w, r, http.StatusBadRequest, "Invalid form")
			return
		}
		search = r.PostFormValue("search")
		category = r.PostFormValue("category")
		sortBy = r.PostFormValue("sortby")
	default:
		//http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		RenderErrorPage(w, r, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if sortBy == "" {
		sortBy = "hot" // Default to hot posts
	}

	// Get posts based on search and category filters
	var posts []Post
	var getErr error

	if search != "" || category != "" {
		// If we have search or category filters, use SearchPosts
		posts, getErr = SearchPosts(search, category)
	} else {
		// Otherwise use GetPosts which handles sorting
		posts, getErr = GetPosts(sortBy)
	}

	if getErr != nil {
		log.Printf("Error fetching posts: %v", getErr)
		//http.Error(w, "Error loading posts", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Error loading posts")
		return
	}

	// If we got posts through SearchPosts, apply sorting
	if search != "" || category != "" {
		posts = SortPosts(posts, sortBy)
	}

	userPostVotes := make(map[int]int)
	if loggedIn && userID != -1 {
		for _, post := range posts {
			userPostVotes[post.ID] = GetUserVoteOnPost(userID, post.ID)
		}
	} else {
		userPostVotes = nil
	}

	// Get all categories for the filter dropdown
	categories, err := GetAllCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		categories = []string{} // Use empty list if there's an error
	}

	// data to be passed to the template
	data := map[string]any{
		"Filters":       map[string]string{"Search": search, "Category": category, "SortBy": sortBy},
		"LoggedIn":      loggedIn,
		"Username":      username,
		"Posts":         posts,
		"UserPostVotes": userPostVotes,
		"Categories":    categories,
	}

	tmpl, err := template.ParseFiles(
		filepath.Join("templates", "base.html"),
		filepath.Join("templates", "index.html"),
	)
	if err != nil {
		//http.Error(w, "Error loading templates", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Error loading templates")
		log.Println("Template error:", err)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		//http.Error(w, "Template execution error", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Template execution error")
		log.Println("Execution error:", err)
	}
}

// RegisterHandler handles the registration page
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// set the current template to be used
	currentTemplate := "templates/register.html"

	// if the request method is GET, render empty registration form
	if r.Method == http.MethodGet {
		exTemplate(w, nil, currentTemplate)
		return
	}

	// parsing data from form
	err := r.ParseForm()
	if err != nil {
		//http.Error(w, "Invalid form", http.StatusBadRequest)
		RenderErrorPage(w, r, http.StatusBadRequest, "Invalid form")
		return
	}

	username := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	repeatPassword := r.FormValue("repeat_password")

	// create data structure to pass to template
	data := map[string]any{
		"Username":       username,
		"Email":          email,
		"Password":       password,
		"RepeatPassword": repeatPassword,
		"Error":          "",
	}

	// checking if all fields are filled
	if username == "" || email == "" || password == "" || repeatPassword == "" {
		data["Error"] = "All fields are required"
		exTemplate(w, data, currentTemplate)
		return
	}

	// checking for password match
	if password != repeatPassword {
		data["Error"] = "Passwords do not match"
		exTemplate(w, data, currentTemplate)
		return
	}

	// checking if user with the same username or email exists
	var exists int
	err = dbManager.QueryRow("SELECT COUNT(*) FROM users WHERE email = ? OR username = ?", email, username).Scan(&exists)
	if err != nil {
		data["Error"] = "Something went wrong. Please try again later."
		exTemplate(w, data, currentTemplate)
		return
	}
	if exists > 0 {
		data["Error"] = "User with this email or username already exists"
		exTemplate(w, data, currentTemplate)
		return
	}

	lionImages := []string{
		"lion1.png", "lion2.png", "lion3.png", "lion4.png", "lion5.png",
		"lion6.png", "lion7.png", "lion8.png", "lion9.png", "lion10.png",
	}
	profileImage := lionImages[rand.Intn(len(lionImages))]

	// creating user aka creating a user entry in db
	data["Error"] = CreateUser(username, email, password, profileImage)
	if data["Error"] != nil {
		exTemplate(w, data, currentTemplate)
		return
	}

	// Create a session and set cookie for automatic login
	sessionToken := sessionManager.CreateSession(email)
	http.SetCookie(w, &http.Cookie{
		Name:  "session_token",
		Value: sessionToken,
		Path:  "/",
	})

	// Redirect to home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// LoginHandler handles the login page
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	currentTemplate := "templates/login.html"
	if r.Method == http.MethodGet {
		exTemplate(w, nil, currentTemplate)
		return
	}

	// parsing data from form
	err := r.ParseForm()
	if err != nil {
		//http.Error(w, "Invalid form", http.StatusBadRequest)
		RenderErrorPage(w, r, http.StatusBadRequest, "Invalid form")
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	// create data structure to pass to template
	data := map[string]any{
		"Email":    email,
		"Password": password,
		"Error":    "",
	}

	// checking if all fields are filled
	if email == "" || password == "" {
		data["Error"] = "Email and password are required"
		exTemplate(w, data, currentTemplate)
		return
	}

	// retrieving hashed password from db
	var dbHashedPassword string
	var username string
	// looking for hashed password for this specific user (via email)
	err = dbManager.QueryRow("SELECT password, username FROM users WHERE email = ?", email).Scan(&dbHashedPassword, &username)
	if err != nil {
		//http.Error(w, "Invalid credentials", http.StatusUnauthorized) - this might be important to pass
		data["Error"] = "Your email or password is incorrect"
		exTemplate(w, data, currentTemplate)
		return
	}

	// checking if the password from the form matches the stored hashed password in the database
	err = bcrypt.CompareHashAndPassword([]byte(dbHashedPassword), []byte(password))
	if err != nil {
		//http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		data["Error"] = "Your email or password is incorrect"
		exTemplate(w, data, currentTemplate)
		return
	}

	// generating a unique session token (like a login key)
	sessionToken := sessionManager.CreateSession(email)

	// setting a session cookie using token
	http.SetCookie(w, &http.Cookie{
		Name:  "session_token",
		Value: sessionToken,
		Path:  "/",
	})

	//log.Printf("✅ %s logged in successfully as %s", email, username)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ProfileHandler handles the user profile page
func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// set the current template to be used
	currentTemplate := "templates/profile.html"

	email := getEmailFromSession(r)
	username := getUsernameFromSession(r)
	loggedIn := loggedInCheck(w, r, true)

	if r.Method == http.MethodPost {
		// Parse multipart form (max 10MB)
		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			//http.Error(w, "Error parsing form", http.StatusBadRequest)
			RenderErrorPage(w, r, http.StatusBadRequest, "Error parsing form")
			return
		}

		newEmail := r.FormValue("email")
		newUsername := r.FormValue("username")
		newPassword := r.FormValue("password")
		newAvatar := r.FormValue("profile_image")

		// Handle file upload if present
		file, handler, err := r.FormFile("profile_image")
		if err == nil {
			defer file.Close()

			// Check file type
			if !strings.HasPrefix(handler.Header.Get("Content-Type"), "image/") {
				//http.Error(w, "File must be an image", http.StatusBadRequest)
				RenderErrorPage(w, r, http.StatusBadRequest, "File must be an image")
				return
			}

			// Create uploads directory if it doesn't exist
			uploadDir := "static/lions/uploads"
			if err := os.MkdirAll(uploadDir, 0755); err != nil {
				log.Printf("❌ Failed to create upload directory: %v", err)
				//http.Error(w, "Server error", http.StatusInternalServerError)
				RenderErrorPage(w, r, http.StatusInternalServerError, "Server error")
				return
			}

			// Generate unique filename
			filename := fmt.Sprintf("user_%s_%s", username, handler.Filename)
			filepath := path.Join(uploadDir, filename)

			// Save the file
			dst, err := os.Create(filepath)
			if err != nil {
				log.Printf("❌ Failed to create file: %v", err)
				//http.Error(w, "Failed to save image", http.StatusInternalServerError)
				RenderErrorPage(w, r, http.StatusInternalServerError, "Failed to save image")
				return
			}
			defer dst.Close()

			if _, err := io.Copy(dst, file); err != nil {
				log.Printf("❌ Failed to save file: %v", err)
				//http.Error(w, "Failed to save image", http.StatusInternalServerError)
				RenderErrorPage(w, r, http.StatusInternalServerError, "Failed to save image")
				return
			}

			// Use the uploaded file as profile image
			newAvatar = "uploads/" + filename
		}

		// Start transaction for profile update
		err = dbManager.Transaction(func(tx *sql.Tx) error {
			// Update basic profile info
			_, err := tx.Exec(`
				UPDATE users
				SET email = ?, username = ?, profile_image = ?
				WHERE username = ?`,
				newEmail, newUsername, newAvatar, username)
			if err != nil {
				return fmt.Errorf("profile update failed: %v", err)
			}

			// Update password if provided
			if newPassword != "" {
				hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
				if err != nil {
					return fmt.Errorf("password hashing failed: %v", err)
				}

				_, err = tx.Exec("UPDATE users SET password = ? WHERE username = ?",
					hashedPassword, newUsername)
				if err != nil {
					return fmt.Errorf("password update failed: %v", err)
				}
			}
			return nil
		})

		if err != nil {
			log.Printf("❌ Transaction failed: %v", err)
			RenderErrorPage(w, r, http.StatusInternalServerError, "Failed to update profile")
			return
		}

		// Update session if email changed
		if email != newEmail {
			cookie, _ := r.Cookie("session_token")
			sessionManager.DeleteSession(cookie.Value)
			sessionToken := sessionManager.CreateSession(newEmail)
			http.SetCookie(w, &http.Cookie{
				Name:     "session_token",
				Value:    sessionToken,
				Path:     "/",
				HttpOnly: true,
				MaxAge:   86400 * 7, // 7 days
			})
		}

		log.Printf("✅ Profile updated for %s", newUsername)
		http.Redirect(w, r, "/profile?success=Profile+updated+successfully!", http.StatusSeeOther)
		return
	}

	var profileImage string
	err := dbManager.QueryRow("SELECT email, profile_image FROM users WHERE username = ?", username).Scan(&email, &profileImage)
	if err != nil {
		log.Printf("❌ Profile DB error for [%s]: %v", username, err)
		//http.Error(w, "Could not load profile", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Could not load profile")
		return
	}

	// Fetch user's posts
	userPosts, err := GetUserPosts(username)
	if err != nil {
		log.Printf("❌ Failed to fetch user posts: %v", err)
		//http.Error(w, "Could not load posts", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Could not load posts")
		return
	}

	// Fetch liked posts
	likedPosts, err := GetUserLikedPosts(username)
	if err != nil {
		log.Printf("❌ Failed to fetch liked posts: %v", err)
		//http.Error(w, "Could not load liked posts", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Could not load liked posts")
		return
	}

	// Fetch user's post and liked post votes
	userPostVotes := make(map[int]int)
	if loggedIn {
		userID := GetUserIDByUsername(username)
		for _, post := range userPosts {
			userPostVotes[post.ID] = GetUserVoteOnPost(userID, post.ID)
		}
		for _, post := range likedPosts {
			userPostVotes[post.ID] = GetUserVoteOnPost(userID, post.ID)
		}
	} else {
		userPostVotes = nil
	}

	view := r.URL.Query().Get("view")
	if view == "" {
		view = "posts"
	}

	data := map[string]any{
		"Username":      username,
		"Email":         email,
		"ProfileImage":  profileImage,
		"UserPosts":     userPosts,
		"LikedPosts":    likedPosts,
		"UserPostVotes": userPostVotes,
		"AvailableImages": []string{
			"lion1.png", "lion2.png", "lion3.png", "lion4.png", "lion5.png",
			"lion6.png", "lion7.png", "lion8.png", "lion9.png", "lion10.png",
		},
		"Success":  r.URL.Query().Get("success"),
		"Error":    r.URL.Query().Get("error"),
		"LoggedIn": loggedIn,
		"View":     view,
	}

	exTemplate(w, data, currentTemplate)
}

// logging the user out by deleting their session token & expiring the session cookie
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// retrieve the session cookie
	if cookie, err := r.Cookie("session_token"); err == nil {
		sessionManager.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	// redirecting user to the home page after logout
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// NotFoundHandler handles 404 errors
func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	// set the current template to be used
	currentTemplate := "templates/404.html"
	// Check if user is logged in
	loggedIn := loggedInCheck(w, r, false)
	username := getUsernameFromSession(r)
	data := map[string]any{
		"LoggedIn": loggedIn,
		"Username": username,
	}
	exTemplate(w, data, currentTemplate)
}

// UserProfileHandler handles user profile pages
func UserProfileHandler(w http.ResponseWriter, r *http.Request) {
	currentTemplate := "templates/user_profile.html"

	// Extract username from URL
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}

	profileUsername := parts[2] // The username whose profile we're viewing

	loggedIn := loggedInCheck(w, r, false)
	currentUsername := getUsernameFromSession(r) // The currently logged in user

	// Get user profile data
	var profileImage string
	err := dbManager.QueryRow("SELECT profile_image FROM users WHERE username = ?", profileUsername).Scan(&profileImage)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
		log.Printf("Error fetching user profile: %v", err)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Error loading profile")
		return
	}

	// Fetch profile user's posts (using profileUsername instead of currentUsername)
	userPosts, err := GetUserPosts(profileUsername)
	if err != nil {
		log.Printf("Error fetching user posts: %v", err)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Error loading posts")
		return
	}

	// Fetch profile user's liked posts (using profileUsername)
	likedPosts, err := GetUserLikedPosts(profileUsername)
	if err != nil {
		log.Printf("Error fetching liked posts: %v", err)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Error loading liked posts")
		return
	}

	// Fetch current user's votes on the profile user's posts
	userPostVotes := make(map[int]int)
	if loggedIn {
		currentUserID := GetUserIDByUsername(currentUsername) // Get logged-in user's ID for votes
		for _, post := range userPosts {
			userPostVotes[post.ID] = GetUserVoteOnPost(currentUserID, post.ID)
		}
		for _, post := range likedPosts {
			userPostVotes[post.ID] = GetUserVoteOnPost(currentUserID, post.ID)
		}
	} else {
		userPostVotes = nil
	}

	// Get the view type from query parameter, default to "posts"
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "posts"
	}

	data := map[string]any{
		"ProfileUsername": profileUsername, // The user whose profile we're viewing
		"Username":        currentUsername, // The logged in user (for nav bar)
		"ProfileImage":    profileImage,
		"UserPosts":       userPosts,
		"LikedPosts":      likedPosts,
		"UserPostVotes":   userPostVotes,
		"LoggedIn":        loggedIn,
		"View":            view,
		"Posts":           userPosts,
	}

	exTemplate(w, data, currentTemplate)
}

// RenderErrorPage renders a custom error page
func RenderErrorPage(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	loggedIn := loggedInCheck(w, r, false)
	username := getUsernameFromSession(r)

	data := map[string]any{
		"LoggedIn":     loggedIn,
		"Username":     username,
		"ErrorCode":    statusCode,
		"ErrorMessage": message,
	}

	tmpl, err := template.ParseFiles(
		"templates/base.html",
		"templates/error.html",
	)
	if err != nil {
		log.Println("Error parsing error template:", err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(statusCode)

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		log.Println("Error executing error template:", err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
	}
}
