package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// CommentHandler handles comment-related actions
func CommentHandler(w http.ResponseWriter, r *http.Request) {
	// Check if user is logged in
	loggedInCheck(w, r, true)

	log.Printf("CommentHandler called with URL: %s", r.URL.Path)
	// Extract ID from URL path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[1] != "comment" {
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}

	id, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Redirect(w, r, "/notfound", http.StatusSeeOther)
		return
	}

	// Handle actions if path has more parts
	if len(parts) > 3 {
		switch parts[3] {
		case "delete":
			handleCommentDelete(w, r, id)
			return
		case "edit":
			handleEditComment(w, r, id)
			return
		case "like":
			handleLikeComment(w, r, id)
			return
		case "dislike":
			handleDislikeComment(w, r, id)
			return
		case "remVote":
			handleRemoveCommentVote(w, r, id)
			return
		case "reply":
			handleReplyComment(w, r, id)
			return
		default:
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
	}
}

// handleCommentDelete handles the deletion of a comment
func handleCommentDelete(w http.ResponseWriter, r *http.Request, commentID int) {
	loggedInCheck(w, r, true)

	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	comment, err := GetCommentByID(commentID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/notfound", http.StatusSeeOther)
			return
		}
		log.Printf("Error fetching comment: %v", err)
		http.Error(w, "Error fetching comment", http.StatusInternalServerError)
		return
	}

	if comment.UserID != userID {
		http.Error(w, "You are not authorized to delete this comment", http.StatusForbidden)
		return
	}

	if err := SoftDeleteComment(commentID); err != nil {
		log.Printf("Error deleting comment: %v", err)
		http.Error(w, "Error deleting comment", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after dislike
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handleEditComment handles the editing of a comment
func handleEditComment(w http.ResponseWriter, r *http.Request, commentID int) {
	loggedInCheck(w, r, true)

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	content := r.FormValue("edit-content")
	if content == "" {
		http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
		return
	}

	if err := EditComment(commentID, content); err != nil {
		log.Printf("Error editing comment: %v", err)
		http.Error(w, "Error editing comment", http.StatusInternalServerError)
		return
	}

	// Get the comment to find its post ID
	comment, err := GetCommentByID(commentID)
	if err != nil {
		log.Printf("Error fetching comment: %v", err)
		http.Error(w, "Error fetching comment", http.StatusInternalServerError)
		return
	}

	// Redirect back to the post page
	http.Redirect(w, r, fmt.Sprintf("/post/%d#comments", comment.PostID), http.StatusSeeOther)
}

// handleEditComment handles the editing of a comment
func handleReplyComment(w http.ResponseWriter, r *http.Request, commentID int) {
	loggedInCheck(w, r, true)

	// Get the comment first since we need it in both GET and POST cases
	comment, err := GetCommentByID(commentID)
	if err != nil {
		log.Printf("Error fetching comment: %v", err)
		http.Error(w, "Error fetching comment", http.StatusInternalServerError)
		return
	}

	if r.Method == "GET" {
		http.Redirect(w, r, fmt.Sprintf("/post/%d?reply_to=%d#comments", comment.PostID, commentID), http.StatusSeeOther)
		return
	}

	if r.Method == "POST" {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}

		content := r.FormValue("reply-content")
		if content == "" {
			http.Error(w, "Reply cannot be empty", http.StatusBadRequest)
			return
		}

		username := getUsernameFromSession(r)
		userID := GetUserIDByUsername(username)

		fmt.Println("userID:", userID)

		// Create the reply using the new CreateReply function
		if err := CreateReply(commentID, userID, content); err != nil {
			log.Printf("Error creating reply: %v", err)
			http.Error(w, "Error creating reply", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf("/post/%d#comments", comment.PostID), http.StatusSeeOther)
	}
}

// handleReplyRoute handles the reply route
func handleReplyRoute(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 || parts[3] != "delete" {
		NotFoundHandler(w, r)
		return
	}

	replyID, err := strconv.Atoi(parts[2])
	if err != nil {
		NotFoundHandler(w, r)
		return
	}

	handleReplyDelete(w, r, replyID)
}

// handleLikeComment handles the liking of a comment
func handleLikeComment(w http.ResponseWriter, r *http.Request, commentID int) {
	loggedInCheck(w, r, true)

	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if err := LikeComment(userID, commentID); err != nil {
		log.Printf("Error liking comment: %v", err)
		http.Error(w, "Error liking comment", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after dislike
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handleDislikeComment handles the disliking of a comment
func handleDislikeComment(w http.ResponseWriter, r *http.Request, commentID int) {
	loggedInCheck(w, r, true)

	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if err := DislikeComment(userID, commentID); err != nil {
		log.Printf("Error disliking comment: %v", err)
		http.Error(w, "Error disliking comment", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after dislike
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handleRemoveCommentVote handles the removal of a comment vote
func handleRemoveCommentVote(w http.ResponseWriter, r *http.Request, commentID int) {
	loggedInCheck(w, r, true)

	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if err := RemoveCommentVote(userID, commentID); err != nil {
		log.Printf("Error removing comment vote: %v", err)
		http.Error(w, "Error removing comment vote", http.StatusInternalServerError)
		return
	}

	// to stay on the same page after dislike
	ref := r.Referer()
	if ref == "" {
		ref = "/" // fallback
	}
	http.Redirect(w, r, ref, http.StatusSeeOther)
}

// handleReplyDelete handles the deletion of a reply
func handleReplyDelete(w http.ResponseWriter, r *http.Request, replyID int) {
	// Check if user is logged in
	loggedInCheck(w, r, true)

	// Get the reply to check ownership and get post ID for redirect
	reply, err := GetReplyByID(replyID)
	if err != nil {
		log.Printf("Error fetching reply: %v", err)
		http.Error(w, "Error fetching reply", http.StatusInternalServerError)
		return
	}

	// Verify the logged-in user owns this reply
	username := getUsernameFromSession(r)
	userID := GetUserIDByUsername(username)
	if userID != reply.UserID && userID != 1 { // Allow admin (ID 1) to delete any reply
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Delete the reply
	if err := DeleteReply(replyID); err != nil {
		log.Printf("Error deleting reply: %v", err)
		http.Error(w, "Error deleting reply", http.StatusInternalServerError)
		return
	}

	// Redirect back to the post
	http.Redirect(w, r, fmt.Sprintf("/post/%d#comments", reply.PostID), http.StatusSeeOther)
}
