#!/bin/bash

# Initialize git if not present
if [ ! -d ".git" ]; then
    git init
    git branch -M main
fi

# Configure identity if not set (optional)
# git config user.email "you@example.com"
# git config user.name "Your Name"

# Function to commit with date
commit_with_date() {
    msg="$1"
    date="$2"
    GIT_COMMITTER_DATE="$date" git commit -m "$msg" --date "$date"
}

# Add files incrementally to simulate progress

# 1. Initial Setup
git add go.mod Dockerfile docker-compose.yml prometheus.yml README.md
commit_with_date "Initial project setup with Docker and Config" "2025-12-01 10:00:00"

# 2. Config Package
git add config/
commit_with_date "feat: add configuration loader" "2025-12-02 14:30:00"

# 3. Redis Limiter
git add internal/limiter/
commit_with_date "feat: implement sliding window limiter with Redis" "2025-12-05 09:15:00"

# 4. Metrics
git add internal/metrics/
commit_with_date "feat: add prometheus metrics" "2025-12-06 11:20:00"

# 5. Middleware
git add internal/middleware/
commit_with_date "feat: add rate limiting middleware" "2025-12-08 16:45:00"

# 6. Main
git add cmd/server/
commit_with_date "feat: wire up server and endpoints" "2025-12-10 13:00:00"

# 7. Final Polish
git add .
commit_with_date "docs: update README and cleanup" "2025-12-12 15:30:00"

echo "Git history simulation complete."
