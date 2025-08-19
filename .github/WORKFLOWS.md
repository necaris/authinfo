# GitHub Actions Workflows

This project uses GitHub Actions for continuous integration, testing, and automated releases.

## Workflows

### 1. CI Workflow (`.github/workflows/ci.yml`)

**Triggers:**
- Push to `main` or `develop` branches
- Pull requests to `main` branch

**Jobs:**

#### Test Job
- Runs on Ubuntu latest
- Tests with Go 1.21
- Executes all test suites:
  - Unit tests (`make test-unit`)
  - Race condition tests (`make test-race`)
  - Integration tests (`make test-integration`)
  - Benchmark tests (`make test-bench`)
- Generates test coverage report
- Uploads coverage to Codecov

#### Lint Job
- Runs golangci-lint with comprehensive rules
- Enforces code quality and style guidelines

#### Security Job
- Runs Gosec security scanner
- Checks for common security vulnerabilities

#### Build Job
- Cross-compiles for multiple platforms:
  - Linux (amd64, arm64)
  - macOS (amd64, arm64)
  - Windows (amd64)
- Uploads build artifacts
- Only runs if tests and linting pass

#### Cross-Platform Test Job
- Tests on Ubuntu, macOS, and Windows
- Ensures compatibility across operating systems

### 2. Release Workflow (`.github/workflows/release.yml`)

**Triggers:**
- Git tags starting with `v` (e.g., `v1.0.0`)

**Jobs:**

#### Create Release
- Creates GitHub release with generated notes
- Provides download links and documentation

#### Build and Upload
- Builds binaries for all supported platforms
- Includes version information in binaries
- Generates SHA256 checksums for verification
- Uploads binaries and checksums to the release

#### Homebrew (Optional)
- Updates Homebrew formula for stable releases
- Requires `HOMEBREW_TOKEN` secret

## Configuration Files

### `.golangci.yml`
- Comprehensive linting configuration
- Enables security, style, and performance checks
- Excludes test files from certain checks

### Issue Templates
- **Bug Report**: Structured template for reporting bugs
- **Feature Request**: Template for suggesting new features

### Pull Request Template
- Checklist for code quality and testing
- Security review requirements
- Documentation update reminders

## Secrets Required

For full functionality, configure these repository secrets:

- `CODECOV_TOKEN`: For uploading test coverage (optional)
- `HOMEBREW_TOKEN`: For updating Homebrew formula (optional)
- `GITHUB_TOKEN`: Automatically provided by GitHub

## Local Development

Before pushing, ensure your code passes all checks:

```bash
# Run all tests
make test-all

# Run linting locally (requires golangci-lint)
golangci-lint run

# Build for all platforms
make build-all

# Check version functionality
make build-local && ./authinfo --version
```

## Release Process

1. **Prepare Release**
   ```bash
   # Ensure all changes are committed and pushed
   git checkout main
   git pull origin main
   ```

2. **Create Tag**
   ```bash
   # Create and push tag (triggers release workflow)
   git tag v1.0.0
   git push origin v1.0.0
   ```

3. **Monitor Workflow**
   - Check GitHub Actions tab for workflow progress
   - Verify all jobs complete successfully
   - Confirm release is created with all binaries

4. **Post-Release**
   - Update documentation if needed
   - Announce release in relevant channels
   - Monitor for any issues from users

## Troubleshooting

### Common Issues

1. **Test Failures**
   - Check test logs in GitHub Actions
   - Run tests locally: `make test-all`
   - Ensure all dependencies are available

2. **Build Failures**
   - Verify Go version compatibility
   - Check for missing dependencies
   - Review build logs for specific errors

3. **Linting Failures**
   - Run `golangci-lint run` locally
   - Fix reported issues
   - Commit and push changes

4. **Release Issues**
   - Ensure tag follows `v*` pattern
   - Check repository permissions
   - Verify workflow file syntax

### Getting Help

- Check the [GitHub Actions documentation](https://docs.github.com/en/actions)
- Review workflow logs for detailed error information
- Open an issue if problems persist