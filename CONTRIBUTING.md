# Contributing to Microservice Template

Thank you for your interest in contributing! This document provides guidelines and instructions for contributing to this project.

## 🤝 How to Contribute

### Reporting Bugs

1. Check if the bug has already been reported in [Issues](https://github.com/fluvosoft/microservice-springboot-go/issues)
2. If not, create a new issue with:
   - Clear title and description
   - Steps to reproduce
   - Expected vs actual behavior
   - Environment details (OS, Java/Go versions, etc.)

### Suggesting Features

1. Check existing [Issues](https://github.com/fluvosoft/microservice-springboot-go/issues) and [Discussions](https://github.com/fluvosoft/microservice-springboot-go/discussions)
2. Create a new issue or discussion thread
3. Describe the feature and its use case
4. Explain why it would be valuable

### Pull Requests

1. **Fork the repository**
   ```bash
   git clone https://github.com/fluvosoft/microservice-springboot-go.git
   cd microservice-springboot-go
   ```

2. **Create a branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**
   - Follow code style guidelines
   - Add tests if applicable
   - Update documentation

4. **Test your changes**
   ```bash
   # Spring Boot
   cd springboot-service
   mvn test
   
   # Go Service
   cd go-service
   go test ./...
   
   # Docker Compose
   docker-compose up --build
   ```

5. **Commit your changes**
   ```bash
   git commit -m "Add: description of your changes"
   ```

6. **Push to your fork**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **Create a Pull Request**
   - Provide a clear description
   - Reference related issues
   - Add screenshots if UI changes

## 📋 Code Style Guidelines

### Java (Spring Boot)

- Follow Java naming conventions
- Use meaningful variable and method names
- Add Javadoc comments for public methods
- Keep methods focused and small
- Use Lombok where appropriate

### Go

- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
- Use `gofmt` for formatting
- Keep functions small and focused
- Add comments for exported functions
- Follow Go naming conventions

### General

- Write clear, self-documenting code
- Add comments for complex logic
- Keep functions/methods focused
- Follow existing patterns in the codebase

## 🧪 Testing

### Spring Boot

```bash
cd springboot-service
mvn test
```

### Go

```bash
cd go-service
go test ./...
go test -v ./...  # Verbose output
```

### Integration Tests

```bash
docker-compose up -d
# Run integration tests
docker-compose down
```

## 📝 Documentation

- Update README.md if adding new features
- Add code comments for complex logic
- Update API documentation if endpoints change
- Keep examples up to date

## 🔍 Code Review Process

1. All PRs require at least one approval
2. Maintainers will review within 48 hours
3. Address feedback promptly
4. Keep PRs focused and small when possible

## 🎯 Areas for Contribution

- **Bug fixes** - Fix reported issues
- **New features** - Add requested features
- **Documentation** - Improve docs and examples
- **Tests** - Increase test coverage
- **Performance** - Optimize code
- **Security** - Security improvements
- **Examples** - Add usage examples

## ❓ Questions?

- Open a [Discussion](https://github.com/fluvosoft/microservice-springboot-go/discussions)
- Check existing [Issues](https://github.com/fluvosoft/microservice-springboot-go/issues)
- Review [Documentation](README.md)

## 📜 License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing! 🎉
