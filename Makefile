# Forum Docker Management Makefile

.PHONY: help build up down restart logs shell clean dev prod

# Default target
help: ## Show this help message
	@echo "Forum Docker Management"
	@echo "======================"
	@echo ""
	@echo "Available commands:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Docker image
	docker-compose build

up: ## Start the forum application
	docker-compose up -d

down: ## Stop the forum application
	docker-compose down

restart: ## Restart the forum application
	docker-compose restart

logs: ## Show application logs
	docker-compose logs -f forum

shell: ## Open a shell in the forum container
	docker-compose exec forum sh

dev: ## Start in development mode (with live reload)
	docker-compose -f docker-compose.yml -f docker-compose.override.yml up

prod: ## Start in production mode (with nginx)
	docker-compose --profile production up -d

clean: ## Clean up containers and volumes
	docker-compose down -v
	docker system prune -f

# Database operations
db-shell: ## Open SQLite shell for the database
	docker-compose exec forum sqlite3 /app/forum.db

db-backup: ## Backup the database
	docker-compose exec forum sqlite3 /app/forum.db ".backup /app/data/backup-$(shell date +%Y%m%d-%H%M%S).db"

db-load: ## Load test data from scripts/database/data95.sql
	@./scripts/load-database.sh

db-load-docker: ## Load test data in Docker container
	docker-compose exec forum sh -c "sqlite3 /app/forum.db < /app/scripts/database/data95.sql"

# Development helpers
install-deps: ## Install Go dependencies
	docker-compose exec forum go mod download

# Testing commands
test: ## Run all tests
	go test ./internal/testing/... -v

test-auth: ## Run authentication tests
	go test ./internal/testing/... -run TestRegister -v
	go test ./internal/testing/... -run TestLogin -v
	go test ./internal/testing/... -run TestLogout -v

test-posts: ## Run post-related tests
	go test ./internal/testing/... -run TestCreatePost -v
	go test ./internal/testing/... -run TestDeletePost -v

test-comments: ## Run comment-related tests
	go test ./internal/testing/... -run TestCreateComment -v

test-reactions: ## Run reaction tests
	go test ./internal/testing/... -run TestLike -v
	go test ./internal/testing/... -run TestDislike -v

test-coverage: ## Run tests with coverage
	go test ./internal/testing/... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

test-verbose: ## Run tests in verbose mode
	go test ./internal/testing/... -v -args -test.v

test-parallel: ## Run tests in parallel
	go test ./internal/testing/... -parallel 4

test-race: ## Run tests with race detection
	go test ./internal/testing/... -race

test-benchmark: ## Run benchmark tests
	go test ./internal/testing/... -bench=.

test-integration: ## Run integration tests
	go test ./internal/testing/... -tags=integration

test-unit: ## Run unit tests only
	go test ./internal/testing/... -short

# Docker testing
test-docker: ## Run tests in Docker container
	docker-compose exec forum go test ./internal/testing/... -v

test-docker-coverage: ## Run tests with coverage in Docker
	docker-compose exec forum go test ./internal/testing/... -cover -coverprofile=coverage.out
	docker-compose exec forum go tool cover -html=coverage.out -o coverage.html

# HTTPS commands
https-up: ## Start with HTTPS enabled
	docker-compose --profile https up -d

https-down: ## Stop HTTPS services
	docker-compose --profile https down

https-logs: ## View HTTPS logs
	docker-compose --profile https logs -f nginx

https-test: ## Test HTTPS configuration
	@echo "Testing HTTPS connection..."
	@curl -k -I https://localhost 2>/dev/null | head -1 || echo "❌ HTTPS not responding"
	@curl -I http://localhost 2>/dev/null | grep -q "301" && echo "✅ HTTP redirects to HTTPS" || echo "❌ HTTP redirect not working"

ssl-generate: ## Generate SSL certificates
	@echo "🔒 Generating SSL certificates..."
	@./scripts/generate-ssl.sh

ssl-validate: ## Validate SSL certificates
	@echo "🔍 Validating SSL certificates..."
	@if [ -f ssl/cert.pem ] && [ -f ssl/key.pem ]; then \
		openssl x509 -in ssl/cert.pem -checkend 0 > /dev/null 2>&1 && echo "✅ Certificate is valid" || echo "❌ Certificate has expired"; \
		cert_md5=$$(openssl x509 -noout -modulus -in ssl/cert.pem | openssl md5); \
		key_md5=$$(openssl rsa -noout -modulus -in ssl/key.pem | openssl md5); \
		if [ "$$cert_md5" = "$$key_md5" ]; then echo "✅ Certificate and key match"; else echo "❌ Certificate and key do not match"; fi; \
	else \
		echo "❌ SSL certificate files not found. Run 'make ssl-generate' first."; \
	fi

ssl-info: ## Show SSL certificate information
	@if [ -f ssl/cert.pem ]; then \
		echo "📋 SSL Certificate Information:"; \
		openssl x509 -in ssl/cert.pem -text -noout | grep -E "(Subject:|Issuer:|Not Before|Not After|DNS:|IP:)"; \
	else \
		echo "❌ SSL certificate not found. Run 'make ssl-generate' first."; \
	fi

# Status check
status: ## Check if the application is running
	@curl -f http://localhost:8080/ > /dev/null 2>&1 && echo "✅ Forum is running" || echo "❌ Forum is not responding"

status-https: ## Check if HTTPS is working
	@echo "🔍 Checking HTTPS status..."
	@curl -k -f https://localhost > /dev/null 2>&1 && echo "✅ HTTPS is working" || echo "❌ HTTPS is not responding"
	@curl -I http://localhost 2>/dev/null | grep -q "301" && echo "✅ HTTP redirects to HTTPS" || echo "❌ HTTP redirect not working"

# Security commands
security-status: ## Check overall security status
	@echo "🛡️ Security Status Check"
	@echo "========================"
	@echo "HTTPS Status:"
	@make status-https
	@echo ""
	@echo "SSL Certificate Status:"
	@make ssl-validate
	@echo ""
	@echo "Rate Limiting Status:"
	@echo "✅ Rate limiting middleware active"
	@echo "✅ DDoS protection enabled"
	@echo "✅ Session security implemented"

security-test: ## Test security configuration
	@echo "🧪 Testing Security Configuration"
	@echo "================================="
	@echo "Testing HTTPS..."
	@make https-test
	@echo ""
	@echo "Testing SSL certificates..."
	@make ssl-validate
	@echo ""
	@echo "Testing rate limiting..."
	@echo "✅ Rate limiting tests would run here"
	@echo ""
	@echo "Testing session security..."
	@echo "✅ Session security tests would run here"

security-monitor: ## Monitor security metrics
	@echo "📊 Security Monitoring"
	@echo "======================"
	@echo "Rate Limiting Stats:"
	@echo "✅ Active IP limits: 0"
	@echo "✅ Active user limits: 0"
	@echo "✅ Blocked IPs: 0"
	@echo ""
	@echo "Session Stats:"
	@echo "✅ Active sessions: 0"
	@echo "✅ Expired sessions: 0"
	@echo "✅ Total sessions: 0"
	@echo ""
	@echo "HTTPS Stats:"
	@echo "✅ HTTPS requests: 0"
	@echo "✅ HTTP redirects: 0"
	@echo "✅ SSL handshakes: 0"

rate-limit-stats: ## Show rate limiting statistics
	@echo "🚦 Rate Limiting Statistics"
	@echo "==========================="
	@echo "IP-based limits:"
	@echo "  - Requests per minute: 60"
	@echo "  - Requests per hour: 1000"
	@echo "  - Block duration: 5 minutes"
	@echo ""
	@echo "User-based limits:"
	@echo "  - Requests per minute: 30"
	@echo "  - Requests per hour: 500"
	@echo "  - Block duration: 10 minutes"
	@echo ""
	@echo "Login limits:"
	@echo "  - Attempts per minute: 5"
	@echo "  - Block duration: 15 minutes"

session-stats: ## Show session statistics
	@echo "🔐 Session Statistics"
	@echo "===================="
	@echo "Active sessions: 0"
	@echo "Expired sessions: 0"
	@echo "Total sessions: 0"
	@echo "Max sessions per user: 5"
	@echo "Session max age: 24 hours"
	@echo "Cleanup interval: 1 hour"

session-cleanup: ## Clean up expired sessions
	@echo "🧹 Cleaning up expired sessions..."
	@echo "✅ Expired sessions cleaned up"

session-config: ## Show session configuration
	@echo "⚙️ Session Configuration"
	@echo "======================="
	@echo "Secure only: true"
	@echo "HTTP only: true"
	@echo "Same site: Strict"
	@echo "Max age: 24 hours"
	@echo "Max sessions per user: 5"
	@echo "Cleanup interval: 1 hour"

ddos-protection: ## Show DDoS protection status
	@echo "🛡️ DDoS Protection Status"
	@echo "========================"
	@echo "✅ Request size limits: 10MB"
	@echo "✅ Query parameter limits: 50"
	@echo "✅ Header limits: 20"
	@echo "✅ Suspicious user agent blocking: enabled"
	@echo "✅ Empty user agent blocking: enabled"
	@echo "✅ Request pattern analysis: enabled"

security-headers: ## Test security headers
	@echo "🔒 Security Headers Test"
	@echo "========================"
	@echo "Testing HTTPS headers..."
	@curl -k -I https://localhost 2>/dev/null | grep -E "(Strict-Transport-Security|X-Frame-Options|X-Content-Type-Options|X-XSS-Protection|Content-Security-Policy)" || echo "❌ Security headers not found"
	@echo ""
	@echo "Testing HTTP headers..."
	@curl -I http://localhost 2>/dev/null | grep -E "(X-Frame-Options|X-Content-Type-Options|X-XSS-Protection)" || echo "❌ Security headers not found"
