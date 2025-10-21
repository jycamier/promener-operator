# Release Process

This document describes the automated release process for the Promener Operator project.

## Overview

This project uses automated releases with:
- **release-please**: Automated versioning and changelog generation
- **goreleaser**: Multi-platform binary builds and Docker image publishing
- **GitHub Actions**: CI/CD automation

## Release Types

The project has two independent release tracks:

### 1. Operator Release (Application)
- **Location**: Root directory (`.`)
- **Triggers**: Changes to Go code, controllers, API definitions
- **Artifacts**:
  - Multi-arch Docker images (amd64, arm64)
  - Compiled binaries (Linux, macOS, Windows)
  - CRD manifests, RBAC files, samples
- **Updates**: `appVersion` in `helm/promener-operator/Chart.yaml`
- **Tag format**: `v1.2.3`

### 2. Helm Chart Release
- **Location**: `helm/promener-operator/`
- **Triggers**: Changes to Helm templates, values, or chart configuration
- **Artifacts**:
  - Packaged Helm chart
  - Published to GitHub Pages Helm repository
- **Updates**: `version` in `helm/promener-operator/Chart.yaml`
- **Tag format**: `promener-operator-chart-v1.2.3`

## How It Works

### 1. Conventional Commits

All commits must follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```bash
# Feature (minor version bump)
feat: add support for custom annotations
feat(controller): implement audience reconciliation

# Bug fix (patch version bump)
fix: resolve nil pointer in service discovery
fix(helm): correct RBAC permissions

# Breaking change (major version bump)
feat!: change API structure
fix!: remove deprecated fields

# Other types (no version bump, but included in changelog)
docs: update installation guide
refactor: simplify controller logic
perf: optimize service watching
```

### 2. Release Creation

When you push commits to the `main` branch:

1. **release-please** analyzes commits since the last release
2. Opens/updates a "Release PR" with:
   - Updated version numbers
   - Generated CHANGELOG entries
   - Updated `Chart.yaml` files
3. When you **merge the Release PR**:
   - Creates Git tags for the releases
   - Triggers the release workflows

### 3. Operator Release Workflow

When an operator release tag is created (e.g., `v1.0.0`):

1. Runs `make manifests generate` to ensure CRDs are up-to-date
2. Builds multi-arch binaries with goreleaser:
   - Linux (amd64, arm64)
   - macOS (amd64, arm64)
   - Windows (amd64, arm64)
3. Builds multi-arch Docker images:
   - `ghcr.io/jycamier/promener-operator:1.0.0`
   - `ghcr.io/jycamier/promener-operator:latest`
4. Creates GitHub Release with:
   - Changelog from conventional commits
   - Downloadable binaries
   - CRD manifests and samples
   - Docker installation instructions

### 4. Helm Chart Release Workflow

When a chart release tag is created (e.g., `promener-operator-chart-v1.0.0`):

1. Packages the Helm chart with `helm package`
2. Updates the Helm repository on GitHub Pages
3. Uploads the chart to the GitHub Release
4. Users can install with:
   ```bash
   helm repo add promener https://jycamier.github.io/promener-operator
   helm install promener-operator promener/promener-operator
   ```

## Release Scenarios

### Scenario 1: New Feature in Operator

```bash
# Make your changes to the controller code
git add internal/controller/
git commit -m "feat(controller): add support for custom metrics endpoint"
git push origin main
```

**Result**:
- release-please opens/updates PR with version bump (e.g., 0.1.0 → 0.2.0)
- When merged: operator release created, Docker images published
- `appVersion` in Chart.yaml updated to 0.2.0
- Helm chart `version` unchanged

### Scenario 2: Bug Fix in Helm Chart

```bash
# Make your changes to the chart templates
git add helm/promener-operator/
git commit -m "fix(helm): correct service selector labels"
git push origin main
```

**Result**:
- release-please opens/updates PR with chart version bump (e.g., 0.1.0 → 0.1.1)
- When merged: chart release created, Helm repo updated
- Chart `version` updated to 0.1.1
- Operator version and `appVersion` unchanged

### Scenario 3: Both Operator and Chart Changes

```bash
# Make changes to both operator and chart
git add internal/ helm/
git commit -m "feat: add new CRD field and update chart templates"
git push origin main
```

**Result**:
- release-please opens **separate PRs** for each package
- When merged: both releases created independently
- Operator gets new version + Docker images
- Chart gets new version + Helm package

## Manual Release (Emergency)

If you need to create a release manually:

### Operator Release

```bash
# Tag the release
git tag v1.0.0
git push origin v1.0.0

# The release workflow will trigger automatically
```

### Helm Chart Release

```bash
# Package the chart
helm package helm/promener-operator

# Upload to GitHub Release manually
# Update Helm repo index
helm repo index . --url https://jycamier.github.io/promener-operator
```

## Docker Images

All operator releases publish multi-arch Docker images to GitHub Container Registry:

```bash
# Pull specific version
docker pull ghcr.io/jycamier/promener-operator:1.0.0

# Pull latest
docker pull ghcr.io/jycamier/promener-operator:latest
```

Supported architectures:
- `linux/amd64`
- `linux/arm64`

## Helm Repository

The Helm repository is hosted on GitHub Pages:

```bash
# Add the repository
helm repo add promener https://jycamier.github.io/promener-operator

# Search for charts
helm search repo promener

# Install specific version
helm install promener-operator promener/promener-operator --version 1.0.0
```

## Version Strategy

The project follows [Semantic Versioning](https://semver.org/):

- **MAJOR** (1.0.0): Breaking changes to API or behavior
- **MINOR** (0.1.0): New features, backward compatible
- **PATCH** (0.0.1): Bug fixes, backward compatible

Pre-1.0.0 versions may have breaking changes in minor versions.

## Troubleshooting

### Release PR not created

Check that:
- Commits follow Conventional Commits format
- Commits are on the `main` branch
- GitHub Actions has required permissions

### Docker push failed

Ensure:
- `GITHUB_TOKEN` has `packages: write` permission
- GitHub Container Registry is enabled for the repository

### Helm chart not accessible

Verify:
- GitHub Pages is enabled for the repository
- `gh-pages` branch exists and has the chart files
- Repository is public or you have access

## References

- [Conventional Commits](https://www.conventionalcommits.org/)
- [Semantic Versioning](https://semver.org/)
- [release-please Documentation](https://github.com/googleapis/release-please)
- [GoReleaser Documentation](https://goreleaser.com/)
