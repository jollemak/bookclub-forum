package main

import (
	"html/template"
	"log"
	"net/http"
	"sort"
	"time"
)

// Template helper functions
var templateFuncs = template.FuncMap{
	"in": func(item string, items []string) bool {
		for _, i := range items {
			if i == item {
				return true
			}
		}
		return false
	},
}

// exTemplate renders the specified template with the provided data with base template
func exTemplate(w http.ResponseWriter, data map[string]any, templateFile string) {
	tmpl, err := template.New("base.html").Funcs(templateFuncs).ParseFiles("templates/base.html", templateFile)
	if err != nil {
		log.Printf("Error loading template: %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.ExecuteTemplate(w, "base", data)
}

// SortPosts sorts posts based on the specified sorting criteria
func SortPosts(posts []Post, sortBy string) []Post {
	switch sortBy {
	case "hot":
		// Sort by combination of recency and likes
		sort.Slice(posts, func(i, j int) bool {
			// Weight recency and likes
			oneWeekAgo := time.Now().AddDate(0, 0, -7)
			iRecent := posts[i].CreatedAt.After(oneWeekAgo)
			jRecent := posts[j].CreatedAt.After(oneWeekAgo)

			// If one is recent and the other isn't, prioritize the recent one
			if iRecent != jRecent {
				return iRecent
			}

			// Otherwise sort by like ratio
			ratioI := float64(posts[i].Likes) / float64(max(posts[i].Dislikes, 1))
			ratioJ := float64(posts[j].Likes) / float64(max(posts[j].Dislikes, 1))
			if ratioI != ratioJ {
				return ratioI > ratioJ
			}
			return posts[i].Likes > posts[j].Likes
		})
		return posts

	case "new":
		// Sort by creation date, newest first
		sort.Slice(posts, func(i, j int) bool {
			return posts[i].CreatedAt.After(posts[j].CreatedAt)
		})
		return posts

	case "top":
		// Sort by like ratio
		sort.Slice(posts, func(i, j int) bool {
			ratioI := float64(posts[i].Likes) / float64(max(posts[i].Dislikes, 1))
			ratioJ := float64(posts[j].Likes) / float64(max(posts[j].Dislikes, 1))
			if ratioI != ratioJ {
				return ratioI > ratioJ
			}
			return posts[i].Likes > posts[j].Likes
		})
		return posts

	case "controversial":
		// Sort by controversy (posts with most balanced likes/dislikes)
		sort.Slice(posts, func(i, j int) bool {
			if posts[i].Dislikes == 0 && posts[j].Dislikes == 0 {
				return posts[i].Likes > posts[j].Likes
			}
			if posts[i].Dislikes == 0 {
				return false
			}
			if posts[j].Dislikes == 0 {
				return true
			}
			ratioI := float64(posts[i].Likes) / float64(posts[i].Dislikes)
			ratioJ := float64(posts[j].Likes) / float64(posts[j].Dislikes)
			if ratioI != ratioJ {
				return ratioI < ratioJ
			}
			return posts[i].Dislikes > posts[j].Dislikes
		})
		return posts

	default:
		return posts
	}
}

// max returns the larger of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
