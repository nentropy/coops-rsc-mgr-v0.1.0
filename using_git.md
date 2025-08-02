# Using Git & Claude 4.0 - A Beginner's Guide

## Overview
This guide covers two essential tools for modern software development: Git for version control and Claude 4.0 for AI-assisted programming. Written for novice programmers familiar with Java concepts.

---

## Part 1: Git Version Control Fundamentals

### What is Git?
Git is a distributed version control system that tracks changes in your code over time. Think of it as a sophisticated "save system" for your projects that:
- Tracks every change you make
- Allows you to go back to previous versions
- Enables collaboration with other developers
- Prevents losing your work

### Git vs. Other Version Control (Java Developer Perspective)
If you've used Java IDEs like IntelliJ or Eclipse:
- **Local History** in IDE ≈ Git's local commits (but Git is much more powerful)
- **SVN/CVS** (older systems) ≈ Git, but Git is distributed and faster
- **Google Drive/Dropbox** ≈ Basic file sync, but Git tracks changes intelligently

### Core Git Concepts

#### Repository (Repo)
A repository is a project folder that Git tracks. It contains:
```
your-project/
├── .git/           # Git's internal data (don't touch this)
├── src/            # Your source code
├── README.md       # Project documentation
└── .gitignore      # Files to ignore
```

#### Three States of Files
1. **Working Directory**: Files you're currently editing
2. **Staging Area**: Files ready to be committed
3. **Repository**: Files permanently saved in Git history

#### Commits
A commit is a snapshot of your project at a specific time. Each commit has:
- Unique ID (hash): `a1b2c3d4e5f6...`
- Message: "Add user authentication feature"
- Author: Your name and email
- Timestamp: When you made the commit

### Essential Git Commands

#### Initial Setup (One Time Only)
```bash
# Set your identity
git config --global user.name "Your Name"
git config --global user.email "your.email@example.com"

# Check your settings
git config --list
```

#### Starting a New Project
```bash
# Initialize a new Git repository
git init

# Or clone an existing project
git clone https://github.com/username/project-name.git
```

#### Daily Git Workflow
```bash
# 1. Check status of your files
git status

# 2. Add files to staging area
git add filename.go           # Add specific file
git add .                     # Add all files
git add src/                  # Add entire directory

# 3. Commit your changes
git commit -m "Add authentication system"

# 4. Push to remote repository (GitHub, etc.)
git push origin main
```

#### Viewing History and Changes
```bash
# View commit history
git log
git log --oneline             # Compact view

# See what changed
git diff                      # Changes not yet staged
git diff --staged             # Changes staged for commit
git show                      # Show last commit
```

#### Working with Branches
```bash
# List branches
git branch

# Create new branch
git branch feature-user-auth

# Switch to branch
git checkout feature-user-auth

# Create and switch in one command
git checkout -b feature-user-auth

# Merge branch back to main
git checkout main
git merge feature-user-auth

# Delete branch after merging
git branch -d feature-user-auth
```

#### Undoing Changes
```bash
# Undo changes in working directory
git checkout -- filename.go

# Unstage files
git reset filename.go

# Undo last commit (but keep changes)
git reset --soft HEAD~1

# Undo last commit (and discard changes) - CAREFUL!
git reset --hard HEAD~1
```

### Common Git Scenarios

#### Scenario 1: Starting the Coopres Project
```bash
# Navigate to your project
cd coopres-mvp

# Initialize Git
git init

# Add all files
git add .

# Make initial commit
git commit -m "Initial commit: Coopres MVP with authentication"

# Connect to GitHub (if you have a remote repo)
git remote add origin https://github.com/yourusername/coopres-mvp.git
git push -u origin main
```

#### Scenario 2: Daily Development
```bash
# Start work day - check status
git status
git pull origin main          # Get latest changes

# Work on your code...
# Edit files, add features, fix bugs

# Save your work
git add .
git commit -m "Add rate limiting middleware"
git push origin main
```

#### Scenario 3: Feature Development
```bash
# Create feature branch
git checkout -b feature-resource-allocation

# Work on feature...
# Edit files, test, debug

# Commit your work
git add .
git commit -m "Implement resource allocation logic"

# Switch back to main and merge
git checkout main
git merge feature-resource-allocation

# Push to remote
git push origin main

# Clean up
git branch -d feature-resource-allocation
```

#### Scenario 4: Collaboration
```bash
# Get latest changes from team
git pull origin main

# If there are conflicts, Git will tell you
# Edit conflicted files, then:
git add conflicted-file.go
git commit -m "Resolve merge conflict in auth handler"
```

### Git Best Practices

#### 1. Write Good Commit Messages
```bash
# Bad
git commit -m "fix stuff"
git commit -m "update"

# Good
git commit -m "Fix JWT token expiration bug in auth middleware"
git commit -m "Add unit tests for resource validation"
git commit -m "Update README with deployment instructions"
```

#### 2. Commit Often, Push Regularly
```bash
# Good workflow
git add src/handlers/auth.go
git commit -m "Add password validation to auth handler"

git add tests/auth_test.go
git commit -m "Add tests for password validation"

git push origin main  # Push both commits
```

#### 3. Use .gitignore
Create a `.gitignore` file to exclude files you don't want to track:
```
# Go specific
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out

# IDE files
.vscode/
.idea/
*.swp

# Configuration
.env
config.local.yaml

# Logs
*.log
/logs/
```

#### 4. Use Branches for Features
```bash
# Don't work directly on main
git checkout main
# Edit files directly... # BAD

# Instead, use branches
git checkout -b feature-new-endpoint
# Edit files...
git commit -m "Add new API endpoint"
git checkout main
git merge feature-new-endpoint
```

### Troubleshooting Common Issues

#### "I made a mistake in my last commit"
```bash
# If you haven't pushed yet
git commit --amend -m "Corrected commit message"

# If you pushed already, make a new commit
git add .
git commit -m "Fix typo in previous commit"
```

#### "I accidentally deleted a file"
```bash
# Restore file from last commit
git checkout HEAD -- filename.go

# Or restore from specific commit
git checkout a1b2c3d -- filename.go
```

#### "My working directory is messy"
```bash
# Save work temporarily
git stash

# Do something else (switch branches, pull updates)
git checkout other-branch

# Come back and restore work
git checkout main
git stash pop
```

#### "I need to sync with remote repository"
```bash
# Get latest changes
git fetch origin

# See differences
git log HEAD..origin/main

# Merge changes
git pull origin main
```

---

## Part 2: Effective Claude 4.0 Prompting Guide

### Understanding Claude 4.0
Claude 4.0 is an AI assistant that excels at:
- Code generation and debugging
- Architectural advice
- Documentation writing
- Problem-solving guidance
- Learning support

### Core Prompting Principles

#### 1. Be Specific and Clear
```
❌ Bad: "Help me with my code"
✅ Good: "Help me debug this Go JWT authentication function that's returning 'token expired' errors even for fresh tokens"
```

#### 2. Provide Context
```
❌ Bad: "How do I fix this error?"
✅ Good: "I'm building a resource management API in Go using Gin framework. I'm getting this error when testing JWT authentication: [paste error]. Here's the relevant code: [paste code]"
```

#### 3. Specify Your Experience Level
```
✅ "I'm new to Go but experienced in Java. Can you explain goroutines in terms I'd understand?"
✅ "I'm a beginner programmer. Please explain this step-by-step with examples."
```

### Effective Prompting Patterns

#### Pattern 1: Problem-Solution Format
```
"I'm trying to [specific goal] in my Go project.

Current situation:
- I have [describe current state]
- I'm using [technologies/frameworks]
- The problem is [specific issue with error messages]

Expected outcome:
- I want to [desired result]
- It should [specific requirements]

Here's my relevant code:
[paste code]
```

#### Pattern 2: Learning-Oriented Prompts
```
"I'm learning Go coming from Java. Can you:
1. Explain how [Go concept] works
2. Show me a practical example using [specific context]
3. Compare it to [Java equivalent]
4. Point out common mistakes to avoid"
```

#### Pattern 3: Code Review Format
```
"Please review this Go function for:
- Correctness and bugs
- Go best practices
- Performance improvements
- Security considerations

[paste code]

Context: This is part of [project description]"
```

#### Pattern 4: Architecture Guidance
```
"I'm designing [type of system] with these requirements:
- [list requirements]
- Expected scale: [users/requests/data size]
- Technology constraints: [limitations]

Should I use [approach A] or [approach B]? What are the trade-offs?"
```

### Specific Prompting Strategies for Development

#### Getting Code Help
```
"I need help implementing user authentication in Go:

Requirements:
- JWT tokens with 15-minute expiration
- Role-based access (admin, user, readonly)
- Secure password hashing
- Rate limiting for login attempts

I'm using Gin framework. Can you provide:
1. The data structures
2. Authentication middleware
3. Login handler
4. Example usage
```

#### Debugging Assistance
```
"My Go HTTP handler is returning 500 errors:

Error message: [exact error]
Stack trace: [if available]

Code:
[paste relevant code]

What I've tried:
- [list attempts]

Environment:
- Go version: 1.19
- Framework: Gin
```

#### Learning New Concepts
```
"Explain Go interfaces to a Java developer:

1. How are they different from Java interfaces?
2. What's the benefit of implicit implementation?
3. Show me a practical example in the context of a REST API
4. What are common patterns I should know?"
```

#### Code Review and Improvement
```
"Please review this Go code for a resource management system:

[paste code]

Focus on:
- Go idioms and best practices
- Error handling
- Performance
- Security
- Testability

Suggest specific improvements with examples."
```

### Advanced Prompting Techniques

#### Chain of Thought Prompting
```
"Walk me through designing a rate limiting system:

1. What are the different approaches?
2. What are the pros/cons of each?
3. Which would work best for a REST API with 1000 req/min?
4. Show me a Go implementation
5. How would I test it?"
```

#### Comparative Analysis
```
"Compare these two approaches for handling database connections in Go:

Approach A: [describe/paste code]
Approach B: [describe/paste code]

Consider: performance, maintainability, testability, scalability"
```

#### Iterative Refinement
```
"Help me iteratively improve this function:

[paste code]

First iteration: Make it work correctly
Second iteration: Improve error handling
Third iteration: Optimize performance
Fourth iteration: Add comprehensive tests"
```

### Domain-Specific Prompting (Go Development)

#### Testing
```
"Generate comprehensive unit tests for this Go function:

[paste function]

Include:
- Happy path tests
- Error cases
- Edge cases
- Table-driven tests
- Benchmark tests if relevant
```

#### Performance
```
"Analyze this Go code for performance bottlenecks:

[paste code]

Consider:
- Memory allocations
- Goroutine usage
- I/O operations
- Algorithm complexity

Suggest specific optimizations."
```

#### Security
```
"Review this authentication code for security vulnerabilities:

[paste code]

Check for:
- SQL injection
- Authentication bypasses
- Information disclosure
- Input validation
- Cryptographic issues"
```

### Prompting Best Practices

#### DO:
- Be specific about your goal
- Provide relevant context and constraints
- Include error messages and stack traces
- Specify your experience level
- Ask for explanations, not just code
- Request examples and best practices
- Ask follow-up questions

#### DON'T:
- Ask vague questions without context
- Paste entire codebases without focusing
- Expect Claude to debug without information
- Ask for production passwords or secrets
- Request help with unethical activities

### Example: Complete Prompting Session

```
👤 User: "I'm building a resource management API in Go (similar to the Coopres project we discussed). I need help implementing middleware for request logging. I'm new to Go but familiar with Java Spring's interceptors."

🤖 Claude: [Explains middleware concept, provides implementation]

👤 User: "Thanks! This works, but I'm getting performance issues. The logs are blocking the response. How can I make logging asynchronous?"

🤖 Claude: [Explains channels and goroutines, shows async logging]

👤 User: "Perfect! Now I want to add structured logging with trace IDs. How would I modify this to include request correlation IDs?"

🤖 Claude: [Shows context usage and trace ID implementation]
```

### Learning Path Integration

#### Week 1: Basic Git + Simple Prompts
- Learn `git add`, `git commit`, `git push`
- Practice basic "how do I..." prompts with Claude

#### Week 2: Branching + Code Help
- Learn `git branch`, `git merge`
- Ask Claude for code explanations and debugging

#### Week 3: Collaboration + Architecture
- Learn `git pull`, conflict resolution
- Ask Claude for design advice and code reviews

#### Week 4: Advanced Git + Complex Prompts
- Learn `git rebase`, `git stash`
- Use multi-step prompting for complex problems

### Tools Integration

#### Git GUI Tools (Easier for Beginners)
- **GitHub Desktop**: Visual Git interface
- **GitKraken**: Professional Git GUI
- **VS Code**: Built-in Git integration

#### Claude Integration in Development
- Use Claude for explaining Git concepts
- Ask Claude to review your commit messages
- Get architecture advice before major changes
- Use Claude for debugging Git issues

### Troubleshooting Prompts

#### When Claude Doesn't Understand
```
"Let me rephrase: I'm trying to [simpler explanation]. Here's a minimal example: [paste small code snippet]"
```

#### When You Need More Detail
```
"Can you elaborate on step 3? I don't understand how [specific part] works. Can you show me a complete example?"
```

#### When Code Doesn't Work
```
"I tried your suggestion but got this error: [paste error]. Here's exactly what I did: [paste commands/code]"
```

---

## Quick Reference Cards

### Git Cheat Sheet
```bash
# Daily workflow
git status              # Check file status
git add .              # Stage all changes
git commit -m "msg"    # Commit with message
git push origin main   # Push to remote

# Branch workflow
git branch feature-x   # Create branch
git checkout feature-x # Switch branch
git merge feature-x    # Merge branch
git branch -d feature-x # Delete branch

# Undo operations
git checkout -- file  # Undo file changes
git reset HEAD file   # Unstage file
git reset --soft HEAD~1 # Undo last commit
```

### Claude Prompting Template
```
Context: [Your experience level and project type]
Goal: [What you're trying to achieve]
Current state: [What you have now]
Problem: [Specific issue with error messages]
Constraints: [Limitations or requirements]
Code: [Relevant code snippets]
```

### Next Steps
1. Practice Git with your Coopres project
2. Set up a GitHub repository
3. Use Claude to explain any Git concepts you don't understand
4. Start with simple prompts and gradually increase complexity
5. Document your learnings in your project README

Remember: Both Git and Claude are tools to make you more productive. Start simple, practice regularly, and don't be afraid to ask questions!