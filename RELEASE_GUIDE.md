# Release Guide

This guide explains how to push the v0.1.0 release to GitHub and make it available to users.

## Current Status

✅ Git repository initialized
✅ All files committed
✅ v0.1.0 tag created
✅ CHANGELOG.md prepared
✅ GoReleaser configured
✅ GitHub Actions workflows ready

## Next Steps

### 1. Create GitHub Repository

If you haven't already, create a new repository on GitHub:

1. Go to https://github.com/new
2. Repository name: `portkeyai`
3. Description: "Go SDK for Portkey AI Gateway - Self-hosted LLM routing and observability"
4. Public repository
5. **Don't** initialize with README (we already have one)
6. Click "Create repository"

### 2. Push to GitHub

```bash
# Add GitHub as remote
git remote add origin https://github.com/youssefsiam38/portkeyai.git

# Push the code and tags
git branch -M main  # Rename master to main
git push -u origin main
git push origin v0.1.0
```

### 3. Automatic Release

Once you push the tag, GitHub Actions will automatically:

- ✅ Run all tests
- ✅ Run linter
- ✅ Create a GitHub Release
- ✅ Generate release notes from CHANGELOG.md
- ✅ Attach checksums

The release will be available at:
```
https://github.com/youssefsiam38/portkeyai/releases/tag/v0.1.0
```

### 4. Verify Installation

After the release is published, users can install it:

```bash
go get github.com/youssefsiam38/portkeyai@v0.1.0
```

Or latest version:

```bash
go get github.com/youssefsiam38/portkeyai@latest
```

### 5. Update README Badge (Optional)

You can add badges to your README:

```markdown
[![GitHub release](https://img.shields.io/github/v/release/youssefsiam38/portkeyai)](https://github.com/youssefsiam38/portkeyai/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/youssefsiam38/portkeyai)](https://go.dev/)
```

## Making Future Releases

### Patch Release (Bug Fixes)

For bug fixes (0.1.0 → 0.1.1):

```bash
# 1. Make your fixes and commit
git add .
git commit -m "fix: describe the bug fix"

# 2. Update CHANGELOG.md
# Add a new [0.1.1] section

# 3. Create tag
git tag -a v0.1.1 -m "Release v0.1.1 - Bug fixes"

# 4. Push
git push origin main
git push origin v0.1.1
```

### Minor Release (New Features)

For new features (0.1.0 → 0.2.0):

```bash
# 1. Implement features and commit
git add .
git commit -m "feat: add new feature"

# 2. Update CHANGELOG.md
# Add a new [0.2.0] section

# 3. Create tag
git tag -a v0.2.0 -m "Release v0.2.0 - New features"

# 4. Push
git push origin main
git push origin v0.2.0
```

### Major Release (Breaking Changes)

For breaking changes (0.1.0 → 1.0.0):

```bash
# 1. Make breaking changes and commit
git add .
git commit -m "feat!: breaking change description"

# 2. Update CHANGELOG.md
# Add a new [1.0.0] section with migration guide

# 3. Create tag
git tag -a v1.0.0 -m "Release v1.0.0 - Breaking changes"

# 4. Push
git push origin main
git push origin v1.0.0
```

## Release Checklist

Before creating a new release, ensure:

- [ ] All tests pass: `go test ./tests/...`
- [ ] Linter passes: `golangci-lint run`
- [ ] CHANGELOG.md is updated
- [ ] Version follows semantic versioning
- [ ] Documentation is up to date
- [ ] Examples work with new changes
- [ ] Breaking changes are documented
- [ ] Migration guide provided (if needed)

## Troubleshooting

### Release Workflow Failed

If the GitHub Actions release workflow fails:

1. Check the Actions tab on GitHub
2. Review the error logs
3. Fix the issue locally
4. Delete the tag: `git tag -d v0.1.0 && git push origin :refs/tags/v0.1.0`
5. Create a new tag and push again

### Tag Already Exists

If you need to move a tag:

```bash
# Delete local tag
git tag -d v0.1.0

# Delete remote tag
git push origin :refs/tags/v0.1.0

# Create new tag
git tag -a v0.1.0 -m "Release v0.1.0"

# Push new tag
git push origin v0.1.0
```

### Manual Release (Without GoReleaser)

If you need to create a release manually:

1. Go to https://github.com/youssefsiam38/portkeyai/releases/new
2. Choose tag: v0.1.0
3. Release title: v0.1.0
4. Copy content from CHANGELOG.md
5. Click "Publish release"

## pkg.go.dev

After releasing, your package will automatically appear on pkg.go.dev:

```
https://pkg.go.dev/github.com/youssefsiam38/portkeyai
```

This usually takes a few minutes after the first import by a user or you can request indexing at:
```
https://pkg.go.dev/github.com/youssefsiam38/portkeyai@v0.1.0
```

## Announcing the Release

Consider announcing your release on:

- [ ] GitHub Discussions
- [ ] Twitter/X
- [ ] Reddit (r/golang, r/programming)
- [ ] Dev.to
- [ ] Hacker News (Show HN)
- [ ] Portkey Discord/Community

## Support

After releasing:

- Monitor GitHub Issues for bug reports
- Respond to questions in Discussions
- Keep CHANGELOG.md updated
- Plan for v0.2.0 features

---

## Summary

You've successfully created v0.1.0! 🎉

**Current State:**
- ✅ 35 files committed
- ✅ 3,261 lines of Go code
- ✅ 36 tests passing
- ✅ v0.1.0 tag created
- ✅ Ready to push to GitHub

**Next:** Push to GitHub and watch the automatic release process!

```bash
git remote add origin https://github.com/youssefsiam38/portkeyai.git
git branch -M main
git push -u origin main
git push origin v0.1.0
```
