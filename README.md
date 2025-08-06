# literary-lions

## 📖 About

**Literary Lions** is a web-based forum tailored for book lovers seeking a clean, organized space to engage in meaningful literary discussions. Designed to replace chaotic paper trails with structured digital conversations, it enables readers to dive into themes, exchange interpretations, and build a lasting archive of book-related insights. Built with **Go** and **SQLite**, and deployable via **Docker**, it creates a modern, accessible hub for both casual readers and devoted members of the club. Just grr 🦁

## 🚀 Features

- ✅ User authentication (email + password, UUID sessions)
- ✅ Secure password encryption (**bcrypt**)
- ✅ Post & comment creation
- ✅ Like/dislike system for posts and comments
- ✅ Category tagging & filtering
- ✅ Public read-only access for unregistered users
- ✅ Dockerized deployment with **SQLite**
- ✅ User profile page with editable info
- ✅ Comment replies (threaded discussions)
- ✅ Search bar to find posts quickly

## 🔐 Security Notes

Passwords are hashed using **bcrypt** before being stored.
User sessions are managed via **UUIDs** stored in cookies.

## 🗂 Project Structure

```md
├── .vscode/ # VSCode editor settings (dev environment)
├── static/ # Static assets (CSS, images)
├── templates/ # HTML templates for rendering pages
├── .dockerignore # Files/folders to ignore when building Docker image
├── .gitignore # Git ignore rules
├── commentHandlers.go # Functions related to comments and replies
├── database.go # Database schema, connection and queries
├── docker-compose.yml # Docker Compose configuration
├── Dockerfile # Docker image setup
├── go.mod # Go module definition
├── go.sum # Go module checksums
├── handlers.go # HTTP handlers for routes and business logic
├── helpers.go # Utility functions
├── main.go # Application entry point
├── postHandlers.go # Functions related to post handling
├── README.md # Project documentation
└── session.go # Functions utilizing cookies and sessions
```

## 🐳 Docker Setup

### 🤝 Prerequisites

- **Docker** installed on your system
- **Docker Compose** installed on your system

### 🧰 Building and Running

1. From the project root directory:

```bash
# Build and start the container
docker compose up --build
# or
sudo docker compose up --build



# Stop the container
docker compose down
# or
sudo docker compose down
```

The application will be available at local port **8080**

### 📄 Common Docker Commands

```bash
# View running containers
docker ps

# View logs
docker compose logs

# Rebuild after changes
docker compose-up --build

# Clean up
docker compose down
docker system prune -f  # Remove unused containers/images
```

### ❗ Troubleshooting

- If you get permission errors, ensure your user is in the docker group:

  ```bash
  sudo usermod -aG docker $USER
  newgrp docker
  ```

- If the container fails to start, check logs:

  ```bash
  docker compose logs
  ```

## 🦁 Authors

**Petr**, **Joel** & **Maria** 🦁
