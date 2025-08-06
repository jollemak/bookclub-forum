package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

// PostHandler handles the display of a single post and its comments
func PostHandler(w http.ResponseWriter, r *http.Request) {
	currentTemplate := "templates/post.html"

	// Extract ID from URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[1] != "post" {
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}
	var editCommentID int
	// Handle actions if path has more parts
	if len(parts) > 3 {
		switch parts[3] {
		case "delete":
			handlePostDelete(w, r, id)
			return
		case "post-edit":
			handlePostEdit(w, r, id)
			return
		case "comment-edit":
			if len(parts) > 4 {
				editCommentID, err = strconv.Atoi(parts[4])
				if err != nil {
					http.Redirect(w, r, "/notfound", http.StatusSeeOther)
					return
				}
			} else {
				http.Redirect(w, r, "/notfound", http.StatusSeeOther)
				return
			}
		case "comment":
			handlePostComment(w, r, id)
			return
		case "like":
			handleLikePost(w, r, id)
			return
		case "dislike":
			handleDislikePost(w, r, id)
			return
		case "remVote":
			handleRemovePostVote(w, r, id)
			return
		default:
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
	}

	// Handle GET request for viewing post
	username := getUsernameFromSession(r)
	loggedIn := loggedInCheck(w, r, false)
	userID := GetUserIDByUsername(username)

	post, err := GetPostByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
		log.Printf("Error fetching post: %v", err)
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}

	log.Printf("Fetching comments for post %d", id)
	comments, err := GetCommentsByPostID(id)
	if err != nil {
		log.Printf("Error fetching comments: %v", err)
		comments = []Comment{}
	}
	log.Printf("Found %d comments", len(comments))
	// Debug each comment
	// for _, comment := range comments {
	// 	log.Printf("Comment: ID=%d, UserID=%d, Username=%s, Content=%s",
	// 		comment.ID, comment.UserID, comment.Username, comment.Content)
	// 	log.Printf("Comment Replies: %+v", comment.Replies)
	// }

	userPostVotes := make(map[int]int)
	userCommentVotes := make(map[int]int)

	if loggedIn {
		userPostVotes[post.ID] = GetUserVoteOnPost(userID, id)

		for _, comment := range comments {
			userCommentVotes[comment.ID] = GetUserVoteOnComment(userID, comment.ID)
		}

	} else {
		userPostVotes = nil
		userCommentVotes = nil
	}

	// Get reply_to parameter if it exists
	replyTo := r.URL.Query().Get("reply_to")
	replyToID, _ := strconv.Atoi(replyTo)

	fmt.Printf("loggedInUserID:%v", userID)

	data := map[string]any{
		"Post":             post,
		"Comments":         comments,
		"LoggedIn":         loggedIn,
		"LoggedInUserID":   userID,
		"Username":         username,
		"UserPostVotes":    userPostVotes,
		"UserCommentVotes": userCommentVotes,
		"CommentToEdit":    editCommentID,
		"CommentToReply":   replyToID,
	}

	log.Printf("Template data: %+v", data)

	// Render the template with the data
	exTemplate(w, data, currentTemplate)
}

// CreatePostHandler handles the creation of a new post
func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	// set the current template to be used
	currentTemplate := "templates/create_post.html"

	// Check if user is logged in
	loggedIn := loggedInCheck(w, r, true)

	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if userID == -1 {
		//http.Error(w, "User not found", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "User not found")
		return
	}

	if r.Method == http.MethodGet {
		// Get categories from database
		categories, err := GetAllCategories()
		if err != nil {
			log.Printf("Error fetching categories: %v", err)
			//http.Error(w, "Error loading categories", http.StatusInternalServerError)
			RenderErrorPage(w, r, http.StatusInternalServerError, "Error loading categories")
			return
		}

		data := map[string]any{
			"Username":   username,
			"LoggedIn":   loggedIn,
			"Categories": categories,
		}

		exTemplate(w, data, currentTemplate)
		return
	}

	// Parse multipart form for file upload
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		//http.Error(w, "Error parsing form", http.StatusBadRequest)
		RenderErrorPage(w, r, http.StatusBadRequest, "Error parsing form")
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categories := r.Form["categories"] // Get multiple categories
	editPostID := r.FormValue("edit-post-id")

	if title == "" || content == "" || len(categories) == 0 {
		//http.Error(w, "Title, content, and at least one category are required", http.StatusBadRequest)
		RenderErrorPage(w, r, http.StatusBadRequest, "Title, content, and at least one category are required")
		return
	}

	// Handle image upload
	var imagePath string
	file, handler, err := r.FormFile("post-image")
	if err == nil {
		defer file.Close()

		// Check file type
		if !strings.HasPrefix(handler.Header.Get("Content-Type"), "image/") {
			//http.Error(w, "File must be an image", http.StatusBadRequest)
			RenderErrorPage(w, r, http.StatusBadRequest, "File must be an image")
			return
		}

		// Create posts directory if it doesn't exist
		uploadDir := "static/posts"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			log.Printf("Failed to create upload directory: %v", err)
			//http.Error(w, "Server error", http.StatusInternalServerError)
			RenderErrorPage(w, r, http.StatusInternalServerError, "Server error")
			return
		}

		// Generate unique filename
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), handler.Filename)
		filepath := path.Join(uploadDir, filename)

		// Save the file
		dst, err := os.Create(filepath)
		if err != nil {
			log.Printf("Failed to create file: %v", err)
			//http.Error(w, "Failed to save image", http.StatusInternalServerError)
			RenderErrorPage(w, r, http.StatusInternalServerError, "Failed to save image")
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			log.Printf("Failed to save file: %v", err)
			//http.Error(w, "Failed to save image", http.StatusInternalServerError)
			RenderErrorPage(w, r, http.StatusInternalServerError, "Failed to save image")
			return
		}

		imagePath = filename
	}

	// Check if the user is trying to edit an existing post
	if editPostID != "" {
		postID, err := strconv.Atoi(editPostID)
		if err != nil {
			//http.Error(w, "Invalid post ID", http.StatusBadRequest)
			// edited message cause Invalid Post ID says nothing to the user
			RenderErrorPage(w, r, http.StatusBadRequest, "Error editing post")
			return
		}
		if err := EditPost(postID, title, content, imagePath, categories); err != nil {
			log.Printf("Error editing post: %v", err)
			//http.Error(w, "Error editing post", http.StatusInternalServerError)
			RenderErrorPage(w, r, http.StatusInternalServerError, "Error editing post")
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
		return
	}

	// Create a new post
	postID, err := CreatePost(userID, title, content, imagePath, categories)
	if err != nil {
		log.Printf("Error creating post: %v", err)
		//http.Error(w, "Error creating post", http.StatusInternalServerError)
		RenderErrorPage(w, r, http.StatusInternalServerError, "Error creating post")
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// handlePostDelete handles the deletion of a post
func handlePostDelete(w http.ResponseWriter, r *http.Request, postID int) {
	username := getUsernameFromSession(r)
	loggedInCheck(w, r, true)
	userID := GetUserIDByUsername(username)
	post, err := GetPostByID(postID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
		log.Printf("Error fetching post: %v", err)
		http.Error(w, "Error fetching post", http.StatusInternalServerError)
		return
	}

	if post.UserID != userID {
		http.Error(w, "You are not authorized to delete this post", http.StatusForbidden)
		return
	}

	if err := SoftDeletePost(postID); err != nil {
		log.Printf("Error deleting post: %v", err)
		http.Error(w, "Error deleting post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// handlePostComment handles the posting of a comment
func handlePostComment(w http.ResponseWriter, r *http.Request, postID int) {
	loggedInCheck(w, r, true)

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(r.FormValue("user_id"))
	if err != nil {
		log.Printf("Invlaid user ID: %v", err)
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Debug logging
	log.Printf("Creating comment: postID=%d, userID=%d, content=%s", postID, userID, content)

	if err := CreateComment(postID, userID, content); err != nil {
		log.Printf("Error creating comment: %v", err)
		http.Error(w, "Error creating comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d#comments", postID), http.StatusSeeOther)
}

// handleLikePost handles the liking of a post
func handleLikePost(w http.ResponseWriter, r *http.Request, postID int) {
	loggedInCheck(w, r, true)
	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if err := LikePost(userID, postID); err != nil {
		log.Printf("Error liking post: %v", err)
		http.Error(w, "Error liking post", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after like
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handleDislikePost handles the disliking of a post
func handleDislikePost(w http.ResponseWriter, r *http.Request, postID int) {
	loggedInCheck(w, r, true)
	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if err := DislikePost(userID, postID); err != nil {
		log.Printf("Error disliking post: %v", err)
		http.Error(w, "Error disliking post", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after dislike
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handleRemovePostVote handles the removal of a post vote
func handleRemovePostVote(w http.ResponseWriter, r *http.Request, postID int) {
	loggedInCheck(w, r, true)
	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if err := RemovePostVote(userID, postID); err != nil {
		log.Printf("Error removing post vote: %v", err)
		http.Error(w, "Error removing post vote", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after dislike
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handlePostEdit handles the editing of a post
func handlePostEdit(w http.ResponseWriter, r *http.Request, id int) {
	// set the current template to be used
	currentTemplate := "templates/create_post.html"

	// Check if user is logged in
	loggedIn := loggedInCheck(w, r, true)
	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)

	// Get the post
	post, err := GetPostByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
		log.Printf("Error fetching post: %v", err)
		http.Error(w, "Error fetching post", http.StatusInternalServerError)
		return
	}

	// Verify ownership
	if post.UserID != userID && userID != 1 { // Allow admin (ID 1) to edit any post
		http.Error(w, "You are not authorized to edit this post", http.StatusForbidden)
		return
	}

	// Get categories from database
	categories, err := GetAllCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		http.Error(w, "Error loading categories", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Username":   username,
		"LoggedIn":   loggedIn,
		"Post":       post,
		"Categories": categories,
	}
	exTemplate(w, data, currentTemplate)
}
