package main

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// DatabaseManager handles database operations with concurrency support
type DatabaseManager struct {
	db *sql.DB
	mu sync.RWMutex
}

// NewDatabaseManager creates a new database manager instance
func NewDatabaseManager(dbPath string) (*DatabaseManager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &DatabaseManager{
		db: db,
		mu: sync.RWMutex{},
	}, nil
}

var dbManager *DatabaseManager

var defaultCategories = []string{
	"📚 intro",
	"🦁 liontalk",
	"😂 memes",
	"📰 book news",
	"📖 review",
	"💬 discussion",
	"🧠 writing tip",
	"📷 fan art",
	"🧙 fantasy",
	"🔍 mysteries",
}

// InitDatabase initializes the database connection and creates all tables
func InitDatabase() {
	var err error
	dbPath := "./forum.db"
	dbManager, err = NewDatabaseManager(dbPath)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	log.Printf("📂 Connected to DB: %s", dbPath)

	createTables()
}

// Close closes the database connection
func (dm *DatabaseManager) Close() error {
	return dm.db.Close()
}

// Transaction executes a function within a database transaction
func (dm *DatabaseManager) Transaction(fn func(*sql.Tx) error) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	tx, err := dm.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}

// QueryRow executes a query that returns a single row
func (dm *DatabaseManager) QueryRow(query string, args ...interface{}) *sql.Row {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.db.QueryRow(query, args...)
}

// Query executes a query that returns rows
func (dm *DatabaseManager) Query(query string, args ...interface{}) (*sql.Rows, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.db.Query(query, args...)
}

// Exec executes a query without returning any rows
func (dm *DatabaseManager) Exec(query string, args ...interface{}) (sql.Result, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	return dm.db.Exec(query, args...)
}

type Post struct {
	ID           int
	UserID       int
	Username     string
	Title        string
	Content      string
	Image        string // Added Image field
	Categories   []string
	CreatedAt    time.Time
	EditedAt     time.Time
	Likes        int
	Dislikes     int
	CommentCount int
}

type Comment struct {
	ID        int
	PostID    int
	UserID    int
	Username  string
	Content   string
	CreatedAt time.Time
	DeletedAt sql.NullTime
	EditedAt  time.Time
	Likes     int
	Dislikes  int
	UserImage string
	Replies   []Reply
}

type Reply struct {
	ID        int
	CommentID int
	UserID    int
	Username  string
	Content   string
	CreatedAt time.Time
	UserImage string
	PostID    int
}

// createTables creates all database tables and initializes default data
func createTables() {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		profile_image TEXT DEFAULT 'lion1.png',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME DEFAULT NULL
	);`

	postsTable := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		post_image TEXT DEFAULT '',  
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME DEFAULT NULL,
		edited_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);`

	commentsTable := `
	CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME DEFAULT NULL,
		edited_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(post_id) REFERENCES posts(id),
		FOREIGN KEY(user_id) REFERENCES users(id)
	);`

	repliesTable := `
	CREATE TABLE IF NOT EXISTS replies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		comment_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(comment_id) REFERENCES comments(id),
		FOREIGN KEY(user_id) REFERENCES users(id)
	);`

	postVotesTable := `
	CREATE TABLE IF NOT EXISTS post_votes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		post_id INTEGER NOT NULL,
		vote INTEGER NOT NULL CHECK(vote IN (0, 1)), -- 1 = like, 0 = dislike
		UNIQUE(user_id, post_id),
		FOREIGN KEY(user_id) REFERENCES users(id),
		FOREIGN KEY(post_id) REFERENCES posts(id)
	);`

	commentsVotesTable := `
	CREATE TABLE IF NOT EXISTS comment_votes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		comment_id INTEGER NOT NULL,
		vote INTEGER NOT NULL CHECK(vote IN (0, 1)), -- 1 = like, 0 = dislike
		UNIQUE(user_id, comment_id),
		FOREIGN KEY(user_id) REFERENCES users(id),
		FOREIGN KEY(comment_id) REFERENCES comments(id)
	);`

	categoriesTable := `
	CREATE TABLE IF NOT EXISTS categories (
	    id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
	);`

	postCategoriesTable := `
	CREATE TABLE IF NOT EXISTS post_categories (
		post_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		PRIMARY KEY (post_id, category_id),
		FOREIGN KEY(post_id) REFERENCES posts(id),
		FOREIGN KEY(category_id) REFERENCES categories(id)
	);`

	// creating a list of sql statements
	statements := []string{
		usersTable, postsTable, commentsTable, postVotesTable,
		commentsVotesTable, categoriesTable, postCategoriesTable,
		repliesTable,
	}

	// looping through and executing each statement = creating table
	for _, stmt := range statements {
		_, err := dbManager.Exec(stmt)
		if err != nil {
			log.Fatalf("Table creation failed: %v\nQuery:\n%s", err, stmt)
		}
	}

	log.Println("All tables created or verified.")

	// Insert default categories if the categories table is empty
	var categoryCount int
	err := dbManager.QueryRow("SELECT COUNT(*) FROM categories").Scan(&categoryCount)
	if err != nil {
		log.Fatal("Failed to count categories:", err)
	}
	if categoryCount == 0 {
		for _, category := range defaultCategories {
			_, err = dbManager.Exec("INSERT INTO categories (name) VALUES (?)", category)
			if err != nil {
				log.Fatal("Failed to insert default category:", err)
			}
		}
		log.Println("Default categories inserted.")
	}

	// Insert a default user if the users table is empty
	var userCount int
	err = dbManager.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	if err != nil {
		log.Fatal("Failed to count users:", err)
	}
	if userCount == 0 {
		// Insert a default user with hashed password
		password, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatal("Failed to hash default password:", err)
		}
		_, err = dbManager.Exec(`
			INSERT INTO users (username, email, password)
			VALUES ('admin', 'admin@admin', ?)`, string(password))
		if err != nil {
			log.Fatal("Failed to insert default user:", err)
		}
		log.Println("Admin user inserted.")
	}

	// Insert a default post if the posts table is empty
	var count int
	err = dbManager.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count)
	if err != nil {
		log.Fatal("Failed to count posts:", err)
	}
	if count == 0 {
		// First create the post
		result, err := dbManager.Exec(`
			INSERT INTO posts (user_id, title, content)
			VALUES (1, 'Welcome to the Forum', 'This is the first post in the forum!')`)
		if err != nil {
			log.Fatal("Failed to insert default post:", err)
		}

		// Get the post ID
		postID, err := result.LastInsertId()
		if err != nil {
			log.Fatal("Failed to get post ID:", err)
		}

		// Link post to category (using existing "📚 intro" category)
		_, err = dbManager.Exec(`
			INSERT INTO post_categories (post_id, category_id)
			SELECT ?, id FROM categories WHERE name = ?
		`, postID, "📚 intro")
		if err != nil {
			log.Fatal("Failed to link post to category:", err)
		}

		log.Println("Default post inserted.")
	}

}

// GetPosts fetches all posts from the database with sorting options
func GetPosts(sortBy string) ([]Post, error) {
	var query string
	var args []interface{}

	// Base query that gets all posts
	baseQuery := `
        SELECT 
            p.id, p.user_id, u.username, p.title, p.content, p.post_image, p.created_at, p.edited_at,
            COUNT(CASE WHEN v.vote = 1 THEN 1 END) as likes,
            COUNT(CASE WHEN v.vote = 0 THEN 1 END) as dislikes,
            (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id AND c.deleted_at IS NULL) as comment_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN post_votes v ON p.id = v.post_id
        WHERE p.deleted_at IS NULL`

	switch sortBy {
	case "hot":
		// Hot: Posts from the last week
		query = baseQuery + " AND p.created_at >= ? GROUP BY p.id ORDER BY likes DESC, p.created_at DESC"
		args = append(args, time.Now().AddDate(0, 0, -7))
	case "new":
		// New: Sort by creation date
		query = baseQuery + " GROUP BY p.id ORDER BY p.created_at DESC"
	case "top":
		// Top: Sort by total likes
		query = baseQuery + " GROUP BY p.id ORDER BY likes DESC, p.created_at DESC"
	case "controversial":
		// Controversial: Posts with most dislikes
		query = baseQuery + " GROUP BY p.id HAVING dislikes > 0 ORDER BY dislikes DESC, p.created_at DESC"
	default:
		// Default to hot posts
		query = baseQuery + " AND p.created_at >= ? GROUP BY p.id ORDER BY likes DESC, p.created_at DESC"
		args = append(args, time.Now().AddDate(0, 0, -7))
	}

	rows, err := dbManager.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.Image,
			&p.CreatedAt, &p.EditedAt, &p.Likes, &p.Dislikes, &p.CommentCount,
		)
		if err != nil {
			return nil, err
		}

		categories, err := GetPostCategories(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, nil
}

// SearchPosts fetches posts based on a search term and category
func SearchPosts(searchTerm, categoryTerm string) ([]Post, error) {
	// Base query without category filtering
	query := `
        SELECT DISTINCT
            p.id, p.user_id, u.username, p.title, p.content, p.post_image, p.created_at, p.edited_at,
            COUNT(CASE WHEN v.vote = 1 THEN 1 END) as likes,
            COUNT(CASE WHEN v.vote = 0 THEN 1 END) as dislikes,
            (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id AND c.deleted_at IS NULL) as comment_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN post_votes v ON p.id = v.post_id
        WHERE p.deleted_at IS NULL`

	var args []interface{}

	// Add search condition if search term is provided
	if searchTerm != "" {
		query += " AND (p.title LIKE ? OR p.content LIKE ?)"
		args = append(args, "%"+searchTerm+"%", "%"+searchTerm+"%")
	}

	// Add category condition if category is provided
	if categoryTerm != "" {
		query += `
            AND EXISTS (
                SELECT 1 FROM post_categories pc
                JOIN categories c ON pc.category_id = c.id
                WHERE pc.post_id = p.id AND c.name = ?
            )`
		args = append(args, categoryTerm)
	}

	// Add group by and order by
	query += " GROUP BY p.id ORDER BY p.created_at DESC"

	rows, err := dbManager.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.Image,
			&p.CreatedAt, &p.EditedAt, &p.Likes, &p.Dislikes, &p.CommentCount,
		)
		if err != nil {
			return nil, err
		}

		categories, err := GetPostCategories(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, nil
}

// GetUserIDByUsername fetches the user ID by username
func GetUserIDByUsername(username string) int {
	// Query to fetch the user ID by username
	query := "SELECT id FROM users WHERE username = ?"
	var userID int
	err := dbManager.QueryRow(query, username).Scan(&userID)
	if err != nil {
		return -1
	}
	return userID
}

// GetPostByID fetches a single post by its ID, including categories
func GetPostByID(postID int) (Post, error) {
	query := `
        SELECT
            p.id, p.user_id, u.username, p.title, p.content, p.post_image, p.created_at, p.edited_at,
            COUNT(CASE WHEN v.vote = 1 THEN 1 END) as likes,
            COUNT(CASE WHEN v.vote = 0 THEN 1 END) as dislikes,
            (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id AND c.deleted_at IS NULL) as comment_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN post_votes v ON p.id = v.post_id
        WHERE p.deleted_at IS NULL AND p.id = ?
        GROUP BY p.id`

	var p Post
	err := dbManager.QueryRow(query, postID).Scan(
		&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.Image,
		&p.CreatedAt, &p.EditedAt, &p.Likes, &p.Dislikes, &p.CommentCount,
	)
	if err != nil {
		return Post{}, err
	}

	// Fetch categories for this post
	categories, err := GetPostCategories(p.ID)
	if err != nil {
		return Post{}, err
	}
	p.Categories = categories

	return p, nil
}

// GetCommentsByPostID fetches comments for a specific post, including like/dislike counts
func GetCommentsByPostID(postID int) ([]Comment, error) {
	query := `
        SELECT 
            c.id, 
            c.post_id, 
            c.user_id, 
            u.username, 
            c.content,
            c.created_at, 
            c.deleted_at, 
            c.edited_at,
            COALESCE(l.likes, 0) as likes,
            COALESCE(d.dislikes, 0) as dislikes,
            u.profile_image
        FROM comments c
        LEFT JOIN users u ON c.user_id = u.id
        LEFT JOIN (
            SELECT comment_id, COUNT(*) as likes 
            FROM comment_votes 
            WHERE vote = 1 
            GROUP BY comment_id
        ) l ON c.id = l.comment_id
        LEFT JOIN (
            SELECT comment_id, COUNT(*) as dislikes 
            FROM comment_votes 
            WHERE vote = 0 
            GROUP BY comment_id
        ) d ON c.id = d.comment_id
        WHERE c.post_id = ? AND c.deleted_at IS NULL
        ORDER BY c.created_at DESC`

	rows, err := dbManager.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		err := rows.Scan(
			&c.ID,
			&c.PostID,
			&c.UserID,
			&c.Username,
			&c.Content,
			&c.CreatedAt,
			&c.DeletedAt,
			&c.EditedAt,
			&c.Likes,
			&c.Dislikes,
			&c.UserImage,
		)
		if err != nil {
			return nil, err
		}

		// Fetch replies for this comment
		replyQuery := `
            SELECT r.id, r.comment_id, r.user_id, u.username, r.content, r.created_at, u.profile_image
            FROM replies r
            JOIN users u ON r.user_id = u.id
            WHERE r.comment_id = ?
            ORDER BY r.created_at ASC`

		replyRows, err := dbManager.Query(replyQuery, c.ID)
		if err != nil {
			return nil, err
		}
		defer replyRows.Close()

		for replyRows.Next() {
			var reply Reply
			err := replyRows.Scan(
				&reply.ID,
				&reply.CommentID,
				&reply.UserID,
				&reply.Username,
				&reply.Content,
				&reply.CreatedAt,
				&reply.UserImage,
			)
			if err != nil {
				return nil, err
			}
			c.Replies = append(c.Replies, reply)
		}

		comments = append(comments, c)
	}

	return comments, nil
}

// GetUserPosts fetches posts by a specific user
func GetUserPosts(username string) ([]Post, error) {
	query := `
        SELECT
            p.id, p.user_id, u.username, p.title, p.content, p.post_image, p.created_at, p.edited_at,
            COUNT(CASE WHEN v2.vote = 1 THEN 1 END) as likes,
            COUNT(CASE WHEN v2.vote = 0 THEN 1 END) as dislikes,
            (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id AND c.deleted_at IS NULL) as comment_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        LEFT JOIN post_votes v2 ON p.id = v2.post_id
        WHERE u.username = ? AND p.deleted_at IS NULL
        GROUP BY p.id
        ORDER BY p.created_at DESC`

	rows, err := dbManager.Query(query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.Image,
			&p.CreatedAt, &p.EditedAt, &p.Likes, &p.Dislikes, &p.CommentCount,
		)
		if err != nil {
			return nil, err
		}

		// Fetch categories for this post
		categories, err := GetPostCategories(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, nil
}

// GetUserLikedPosts fetches posts liked by a specific user
func GetUserLikedPosts(username string) ([]Post, error) {
	// Query to fetch posts liked by the user
	query := `
        SELECT
            p.id, p.user_id, u.username, p.title, p.content, p.post_image, p.created_at, p.edited_at,
            COUNT(CASE WHEN v2.vote = 1 THEN 1 END) as likes,
            COUNT(CASE WHEN v2.vote = 0 THEN 1 END) as dislikes,
            (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id AND c.deleted_at IS NULL) as comment_count
        FROM posts p
        JOIN users u ON p.user_id = u.id
        JOIN post_votes v ON p.id = v.post_id
        LEFT JOIN post_votes v2 ON p.id = v2.post_id
        JOIN users voter ON v.user_id = voter.id
        WHERE voter.username = ? AND v.vote = 1 AND p.deleted_at IS NULL
        GROUP BY p.id
        ORDER BY p.created_at DESC`

	rows, err := dbManager.Query(query, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.Image,
			&p.CreatedAt, &p.EditedAt, &p.Likes, &p.Dislikes, &p.CommentCount,
		)
		if err != nil {
			return nil, err
		}

		// Fetch categories for this post
		categories, err := GetPostCategories(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, nil
}

// CreateUser creates a new user in the database
func CreateUser(username, email, password, profileImage string) error {
	// checking if username or email already exist
	var exists bool
	err := dbManager.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = ? OR email = ?)", username, email).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("username or email already exists")
	}

	// hashing password to ensure that the password is not stored as plain text in the db
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// inserting data into users table, including profile image
	_, err = dbManager.Exec(
		"INSERT INTO users (username, email, password, profile_image) VALUES (?, ?, ?, ?)",
		username, email, string(hashedPassword), profileImage,
	)
	if err == nil {
		log.Printf("✅ User %s created successfully with image %s", username, profileImage)
	}
	return err
}

// SoftDeleteUser marks a user as deleted without removing them from the database
func SoftDeleteUser(userID int) error {
	_, err := dbManager.Exec(`
		UPDATE users
		SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = ?`, userID)
	return err
}

// CreatePost creates a new post with multiple categories
func CreatePost(userID int, title, content, image string, categories []string) (int, error) {
	var postID int64
	err := dbManager.Transaction(func(tx *sql.Tx) error {
		// Insert the post
		result, err := tx.Exec(`
			INSERT INTO posts (user_id, title, content, post_image)
			VALUES (?, ?, ?, ?)`,
			userID, title, content, image)
		if err != nil {
			return err
		}

		// Get the post ID
		postID, err = result.LastInsertId()
		if err != nil {
			return err
		}

		// Add categories
		for _, category := range categories {
			// Ensure category exists
			_, err = tx.Exec("INSERT OR IGNORE INTO categories (name) VALUES (?)", category)
			if err != nil {
				return err
			}

			// Link category to post
			_, err = tx.Exec(`
				INSERT INTO post_categories (post_id, category_id)
				SELECT ?, id FROM categories WHERE name = ?
			`, postID, category)
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	return int(postID), nil
}

// EditPost updates a post and its categories
func EditPost(postID int, title, content, image string, categories []string) error {
	return dbManager.Transaction(func(tx *sql.Tx) error {
		// Update post content
		var query string
		var args []interface{}
		if image != "" {
			query = `UPDATE posts SET title = ?, content = ?, post_image = ?, edited_at = CURRENT_TIMESTAMP WHERE id = ?`
			args = []interface{}{title, content, image, postID}
		} else {
			query = `UPDATE posts SET title = ?, content = ?, edited_at = CURRENT_TIMESTAMP WHERE id = ?`
			args = []interface{}{title, content, postID}
		}

		_, err := tx.Exec(query, args...)
		if err != nil {
			return err
		}

		// Remove existing categories for the post
		_, err = tx.Exec("DELETE FROM post_categories WHERE post_id = ?", postID)
		if err != nil {
			return err
		}

		// Add each category
		for _, category := range categories {
			// First ensure the category exists
			_, err = tx.Exec("INSERT OR IGNORE INTO categories (name) VALUES (?)", category)
			if err != nil {
				return err
			}

			// Then link it to the post
			_, err = tx.Exec(`
				INSERT INTO post_categories (post_id, category_id)
				SELECT ?, id FROM categories WHERE name = ?
			`, postID, category)
			if err != nil {
				return err
			}
		}

		return nil
	})
}

// LikePost adds a like to a post
func LikePost(userID, postID int) error {
	_, err := dbManager.Exec(`
		INSERT INTO post_votes (user_id, post_id, vote)
		VALUES (?, ?, 1)
		ON CONFLICT(user_id, post_id) DO UPDATE SET vote = 1`,
		userID, postID)
	return err
}

// DislikePost adds a dislike to a post
func DislikePost(userID, postID int) error {
	_, err := dbManager.Exec(`
		INSERT INTO post_votes (user_id, post_id, vote)
		VALUES (?, ?, 0)
		ON CONFLICT(user_id, post_id) DO UPDATE SET vote = 0`,
		userID, postID)
	return err
}

// RemovePostVote removes a like/dislike from a post
func RemovePostVote(userID, postID int) error {
	_, err := dbManager.Exec(`
		DELETE FROM post_votes
		WHERE user_id = ? AND post_id = ?`, userID, postID)
	return err
}

// SoftDeletePost marks a post as deleted
func SoftDeletePost(postID int) error {
	_, err := dbManager.Exec(`
        UPDATE posts
        SET deleted_at = CURRENT_TIMESTAMP
        WHERE id = ?`, postID)
	return err
}

// RestorePost restores a soft-deleted post
func RestorePost(postID int) error {
	_, err := dbManager.Exec(`
		UPDATE posts
		SET deleted_at = NULL
		WHERE id = ?`, postID)
	return err
}

// CreateComment creates a new comment on a post
func CreateComment(postID, userID int, content string) error {
	_, err := dbManager.Exec(`
		INSERT INTO comments (post_id, user_id, content)
		VALUES (?, ?, ?)`,
		postID, userID, content)
	if err != nil {
		return err
	}
	return nil
}

// EditComment updates the content of a comment
func EditComment(commentID int, content string) error {
	_, err := dbManager.Exec(`
		UPDATE comments
		SET content = ?, edited_at = CURRENT_TIMESTAMP
		WHERE id = ?`, content, commentID)
	return err
}

// GetCommentByID fetches a single comment by its ID, including like/dislike counts
func GetCommentByID(commentID int) (Comment, error) {
	query := `
		SELECT
			c.id, c.post_id, c.user_id, u.username, c.content, c.created_at, c.edited_at,
			COUNT(CASE WHEN cv.vote = 1 THEN 1 END) as likes,
			COUNT(CASE WHEN cv.vote = 0 THEN 1 END) as dislikes
		FROM comments c
		JOIN users u ON c.user_id = u.id
		LEFT JOIN comment_votes cv ON c.id = cv.comment_id
		WHERE c.id = ? AND c.deleted_at IS NULL
		GROUP BY c.id`

	var c Comment

	// Execute the query
	err := dbManager.QueryRow(query, commentID).Scan(
		&c.ID, &c.PostID, &c.UserID, &c.Username, &c.Content, &c.CreatedAt, &c.EditedAt,
		&c.Likes, &c.Dislikes,
	)
	if err != nil {
		return Comment{}, err
	}
	return c, nil
}

// SoftDeleteComment makrs a comment as deleted
func SoftDeleteComment(commentID int) error {
	_, err := dbManager.Exec(`
		UPDATE comments
		SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = ?`, commentID)
	return err
}

// RestoreComment restores a soft-deleted comment
func RestoreComment(commentID int) error {
	_, err := dbManager.Exec(`
		UPDATE comments
		SET deleted_at = NULL
		WHERE id = ?`, commentID)
	return err
}

// LikeComment adds a like to a comment
func LikeComment(userID, commentID int) error {
	_, err := dbManager.Exec(`
		INSERT INTO comment_votes (user_id, comment_id, vote)
		VALUES (?, ?, 1)
		ON CONFLICT(user_id, comment_id) DO UPDATE SET vote = 1`,
		userID, commentID)
	return err
}

// DislikeComment adds a dislike to a comment
func DislikeComment(userID, commentID int) error {
	_, err := dbManager.Exec(`
		INSERT INTO comment_votes (user_id, comment_id, vote)
		VALUES (?, ?, 0)
		ON CONFLICT(user_id, comment_id) DO UPDATE SET vote = 0`,
		userID, commentID)
	return err
}

// RemoveCommentVote removes a like/dislike from a comment
func RemoveCommentVote(userID, commentID int) error {
	_, err := dbManager.Exec(`
		DELETE FROM comment_votes
		WHERE user_id = ? AND comment_id = ?`, userID, commentID)
	return err
}

// GetUserVoteOnPost returns the user's vote on a post (1=like, 0=dislike, -1=no vote)
func GetUserVoteOnPost(userID, postID int) int {
	var vote int
	err := dbManager.QueryRow(`
        SELECT vote FROM post_votes
        WHERE user_id = ? AND post_id = ?`,
		userID, postID).Scan(&vote)
	if err == sql.ErrNoRows {
		return -1
	}
	return vote
}

// GetUserVoteOnComment returns the user's vote on a comment (1=like, 0=dislike, -1=no vote)
func GetUserVoteOnComment(userID, commentID int) int {
	var vote int
	err := dbManager.QueryRow(`
        SELECT vote FROM comment_votes
        WHERE user_id = ? AND comment_id = ?`,
		userID, commentID).Scan(&vote)
	if err == sql.ErrNoRows {
		return -1
	}
	return vote
}

// HardDeletePost deletes a post and all its related data (votes, comments) from the database.
// It uses a transaction to ensure that all deletions are atomic.
// If any deletion fails, the transaction is rolled back.
// This is a practice to comply with GDPR for example
func HardDeletePost(postID int) error {
	return dbManager.Transaction(func(tx *sql.Tx) error {
		// Delete related votes
		_, err := tx.Exec("DELETE FROM post_votes WHERE post_id = ?", postID)
		if err != nil {
			return fmt.Errorf("failed to delete post votes: %v", err)
		}

		// Delete related comments
		_, err = tx.Exec("DELETE FROM comments WHERE post_id = ?", postID)
		if err != nil {
			return fmt.Errorf("failed to delete comments: %v", err)
		}

		// Delete the post
		_, err = tx.Exec("DELETE FROM posts WHERE id = ?", postID)
		if err != nil {
			return fmt.Errorf("failed to delete post: %v", err)
		}

		return nil
	})
}

// HardDeleteUser deletes a user and replaces their posts and comments with "deleted_user".
// Removes all related votes.
func HardDeleteUser(userID int) error {
	return dbManager.Transaction(func(tx *sql.Tx) error {
		// Rename user's posts to "deleted_user"
		_, err := tx.Exec("UPDATE posts SET user_id = (SELECT id FROM users WHERE username = 'deleted_user') WHERE user_id = ?", userID)
		if err != nil {
			return fmt.Errorf("failed to update posts: %v", err)
		}

		// Delete related votes
		_, err = tx.Exec("DELETE FROM post_votes WHERE user_id = ?", userID)
		if err != nil {
			return fmt.Errorf("failed to delete votes: %v", err)
		}

		// Rename user's comments to "deleted_user"
		_, err = tx.Exec("UPDATE comments SET user_id = (SELECT id FROM users WHERE username = 'deleted_user') WHERE user_id = ?", userID)
		if err != nil {
			return fmt.Errorf("failed to update comments: %v", err)
		}

		return nil
	})
}

// GetAllCategories returns all available categories
func GetAllCategories() ([]string, error) {
	rows, err := dbManager.Query("SELECT name FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

// AddCategory adds a new category if it doesn't exist
func AddCategory(name string) error {
	_, err := dbManager.Exec("INSERT OR IGNORE INTO categories (name) VALUES (?)", name)
	return err
}

// GetPostCategories returns all categories for a specific post
func GetPostCategories(postID int) ([]string, error) {
	query := `
		SELECT c.name
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?`

	rows, err := dbManager.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	return categories, nil
}

// UpdatePostCategories updates the categories for a post
func UpdatePostCategories(postID int, categories []string) error {
	return dbManager.Transaction(func(tx *sql.Tx) error {
		// Remove existing categories for the post
		_, err := tx.Exec("DELETE FROM post_categories WHERE post_id = ?", postID)
		if err != nil {
			return err
		}

		// Add each category
		for _, category := range categories {
			// First ensure the category exists
			_, err = tx.Exec("INSERT OR IGNORE INTO categories (name) VALUES (?)", category)
			if err != nil {
				return err
			}

			// Then link it to the post
			_, err = tx.Exec(`
				INSERT INTO post_categories (post_id, category_id)
				SELECT ?, id FROM categories WHERE name = ?
			`, postID, category)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// CreateReply creates a new reply to a comment
func CreateReply(commentID int, userID int, content string) error {
	_, err := dbManager.Exec(`
        INSERT INTO replies (comment_id, user_id, content)
        VALUES (?, ?, ?)`,
		commentID, userID, content)
	return err
}

// DeleteReply deletes a reply by its ID
func DeleteReply(replyID int) error {
	query := `DELETE FROM replies WHERE id = ?`
	result, err := dbManager.Exec(query, replyID)
	if err != nil {
		return fmt.Errorf("error deleting reply: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no reply found with ID %d", replyID)
	}

	return nil
}

// GetReplyByID fetches a single reply by its ID
func GetReplyByID(replyID int) (Reply, error) {
	query := `
        SELECT r.id, r.comment_id, r.user_id, u.username, r.content, r.created_at, u.profile_image
        FROM replies r
        JOIN users u ON r.user_id = u.id
        WHERE r.id = ?`

	var reply Reply
	err := dbManager.QueryRow(query, replyID).Scan(
		&reply.ID,
		&reply.CommentID,
		&reply.UserID,
		&reply.Username,
		&reply.Content,
		&reply.CreatedAt,
		&reply.UserImage,
	)
	if err != nil {
		return Reply{}, fmt.Errorf("error fetching reply: %v", err)
	}

	// Get the post ID through the comment
	err = dbManager.QueryRow("SELECT post_id FROM comments WHERE id = ?", reply.CommentID).Scan(&reply.PostID)
	if err != nil {
		return Reply{}, fmt.Errorf("error fetching post ID: %v", err)
	}

	return reply, nil
}
