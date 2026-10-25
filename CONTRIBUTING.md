# Contributing to NexForum

Thank you for your interest in contributing to NexForum! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Coding Standards](#coding-standards)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Documentation](#documentation)
- [Testing](#testing)
- [Security](#security)

---

## Code of Conduct

We are committed to providing a welcoming and inclusive environment. All contributors are expected to:

- Be respectful and professional
- Provide constructive feedback
- Accept responsibility for errors
- Focus on what's best for the community

---

## Getting Started

### Prerequisites

Before contributing, ensure you have:

- **Go** 1.25+ installed
- **Node.js** 20+ and npm installed
- **PostgreSQL** 15+ (or use Docker)
- **Docker** and Docker Compose (optional but recommended)
- Basic understanding of:
  - Go programming language
  - React/TypeScript
  - PostgreSQL with pgvector extension
  - RESTful API design
  - Git version control

### First Time Setup

```bash
# Clone the repository
git clone https://github.com/nexforum/nexforum.git
cd nexforum

# Copy environment template
cp .env.example .env

# Install dependencies
go mod download
cd web && npm ci

# Start development environment
docker-compose -f deploy/docker-compose.dev.yml up -d postgres valkey minio

# Run migrations
make migrate
```

---

## Development Setup

### Local Development

**Backend**:
```bash
# Configure .env file with local settings
DATABASE_URL=postgresql://postgres:postgres@localhost:5432/nexforum?sslmode=disable
REDIS_URL=valkey://localhost:6379

# Run backend server
go run ./cmd/server
```

**Frontend**:
```bash
cd web
npm install
npm run dev
```

### Using Docker Compose (Recommended)

```bash
# Start all services
make dev

# View logs
make logs

# Stop everything
make stop
```

### Code Editor Setup

#### VS Code Extensions Recommended

- Go (official Microsoft extension)
- Prettier - Code formatter
- ESLint
- Tailwind CSS IntelliSense
- Docker
- PostgreSQL Explorer

#### Important Settings (.vscode/settings.json)

```json
{
  "go.toolsManagement.autoUpdate": true,
  "go.lintTool": "golangci-lint",
  "editor.formatOnSave": true,
  "editor.defaultFormatter": "esbenp.prettier-vscode",
  "typescript.preferences.importModuleSpecifier": "relative",
  "[go]": {
    "editor.defaultFormatter": "golang.go"
  },
  "[typescript]": {
    "editor.defaultFormatter": "esbenp.prettier-vscode"
  }
}
```

---

## How to Contribute

### Finding Issues

1. Check [GitHub Issues](https://github.com/nexforum/nexforum/issues)
2. Look for labels:
   - `good first issue` - Great for beginners
   - `help wanted` - Needs attention
   - `bug` - Confirmed issues
   - `enhancement` - Feature suggestions
3. Comment on an issue to indicate you're working on it
4. Create a new issue if you found a bug or want to suggest features

### Creating a Branch

```bash
# Always start from latest main
git checkout main
git pull origin main

# Create feature branch (use descriptive name)
git checkout -b feature/add-ai-writing-assistant

# Or for bug fix
git checkout -b fix/fix-login-rate-limiting
```

### Development Workflow

1. **Clone and setup** (see above)
2. **Create a branch** for your work
3. **Implement changes** following coding standards
4. **Test locally** thoroughly
5. **Run all checks** (`make ci-check`)
6. **Commit with clear message**
7. **Push to fork** and create PR

---

## Coding Standards

### Go Backend

#### Code Style

- Follow standard Go formatting (gofmt)
- Use `golangci-lint` for linting
- Maximum line length: 100 characters
- Import organization (standard lib → third party → local):

```go
import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	
	"nexforum--git/internal/modules/topics"
)
```

#### Naming Conventions

- Functions: `PascalCase` for exported, `camelCase` for private
- Variables: `camelCase`, meaningful names
- Constants: `PascalCase` or `SCREAMING_SNAKE_CASE`
- Files: lowercase-with-dashes (e.g., `topic-handler.go`)

#### Error Handling

```go
// ✅ Good
if err := repo.Create(ctx, topic); err != nil {
    return response.InternalError("database_error")
}

// ❌ Bad
result, err := repo.Create(ctx, topic)
if err != nil {
    // silent failure
}
```

#### Testing

- Minimum 60% code coverage target
- Use table-driven tests for complex logic
- Name test files: `module_test.go`
- Test function naming: `TestModule_Function_Case`:

```go
func TestTopicService_Create_PublishesEvent(t *testing.T) {
    // Arrange
    repo := mock.NewTopicRepo()
    service := topics.NewService(repo)
    
    // Act
    err := service.Create(ctx, params)
    
    // Assert
    assert.NoError(t, err)
    mock.EventBus.AssertPublished(t, "topic.created")
}
```

---

### Frontend (React + TypeScript)

#### Code Style

- Use Prettier for formatting
- Use ESLint for linting
- Strict TypeScript mode enabled
- No `any` types unless absolutely necessary

#### Component Organization

```typescript
// Components should be colocated near usage
src/pages/topics/
├── TopicsList.tsx
├── TopicCard.tsx
├── TopicForm.tsx
├── routes.tsx           # Route configuration
└── topics.mock.ts       # Mock data
```

#### Naming Conventions

```typescript
// Components: PascalCase
const UserAvatar = () => <div />;

// Hooks: camelCase with 'use' prefix
const useUserPreferences = () => {...};

// Interfaces: PascalCase
interface TopicData {
  id: string;
  title: string;
}

// Constants: SCREAMING_SNAKE_CASE
const MAX_TOPIC_LENGTH = 100;
```

#### Props Interface Pattern

```typescript
interface TopicCardProps {
  topic: TopicData;
  onDelete?: (id: string) => void;
  showActions?: boolean;
}

export const TopicCard: React.FC<TopicCardProps> = ({ 
  topic, 
  onDelete, 
  showActions = false 
}) => {
  // Component implementation
};
```

---

## Commit Guidelines

### Commit Message Format

Use conventional commits format:

```bash
<type>(<scope>): <subject>

[optional body]

[optional footer]
```

#### Types

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting)
- `refactor`: Code refactoring
- `test`: Adding/updating tests
- `chore`: Maintenance tasks

#### Examples

```bash
feat(topics): add AI-powered title suggestions

- Implement OpenAI integration for title generation
- Add quota checking before AI calls
- Update UI with new "Suggest Title" button

Closes #123
```

```bash
fix(auth): resolve rate limiting on password reset

Previously, password reset was not properly rate limited
Added Redis-based counter with 10 attempts per hour limit

Refs #456
```

### Commit Best Practices

- Subject line: Max 50 characters, no period at end
- Body line width: Max 72 characters
- Use present tense ("add feature" not "added feature")
- Reference GitHub issues in commit messages
- One logical change per commit

---

## Pull Request Process

### Before Submitting

- [ ] Code follows project conventions
- [ ] Self-reviewed your code
- [ ] Removed debug statements and console.logs
- [ ] Updated documentation (if needed)
- [ ] Added tests for new functionality
- [ ] Ran `make ci-check` locally
- [ ] Squashed unnecessary commits

### PR Template

Use the provided PR template when creating pull request:

```markdown
## Summary
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manually tested in browser

## Screenshots (if UI changes)
Add screenshots here

## Related Issues
Closes #123
```

### Review Process

1. Maintainers will review within 3-5 business days
2. Address review comments promptly
3. Push additional commits to same branch (no need to squash during review)
4. Once approved, maintainer will merge

---

## Documentation

### Where to Document

- **API changes**: Update OpenAPI spec at `api/openapi/openapi.yaml`
- **Features**: Update relevant README sections
- **Architecture**: Update ADRs in `docs/architecture/adr/`
- **I18n**: Add translation keys to all locale files
- **Config**: Update `.env.example` for new config options

### Writing Quality Documentation

- Use clear, simple language
- Include code examples where helpful
- Keep docs updated with code changes
- Test links are functional
- Use proper heading hierarchy

---

## Testing

### Backend Tests

```bash
# Run all tests
make test

# Run specific package
go test ./internal/modules/topics -v

# With coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Frontend Tests

```bash
# Run unit tests
make web-test

# Run E2E tests (if configured)
cd web && npm run test:e2e
```

### What to Test

- **New features**: Full test coverage
- **Bug fixes**: Regression tests
- **Breaking changes**: Comprehensive validation
- **i18n**: Translation fallback testing
- **Permissions**: Authorization boundary tests

---

## Security

### Reporting Security Issues

⚠️ **Do NOT create public issues for security vulnerabilities**

Instead, email: security@nexforum.org with:
- Description of vulnerability
- Steps to reproduce
- Potential impact
- Suggested mitigation (optional)

### Security Best Practices

- Never commit `.env` files or secrets
- Validate all user input
- Escape output to prevent XSS
- Use parameterized queries (SQLC)
- Rotate API keys regularly
- Keep dependencies updated

---

## Getting Help

### Resources

- 📚 [Documentation](docs/)
- 💬 [Discussions](https://github.com/nexforum/nexforum/discussions)
- 🐛 [Issues](https://github.com/nexforum/nexforum/issues)
- 📧 Email: team@nexforum.org

### Community Channels

- Join our community forum
- Follow on social media
- Attend virtual meetups

---

## Recognition

All contributors are recognized in our [CONTRIBUTORS.md](CONTRIBUTORS.md) file!

Thank you for making NexForum better for everyone! 🙏

---

**Last Updated**: 2026-10-20  
**Version**: 1.0.0
