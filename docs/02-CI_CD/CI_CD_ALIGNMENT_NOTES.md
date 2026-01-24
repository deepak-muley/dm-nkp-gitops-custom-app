# CI/CD Alignment Notes for dm-nkp-gitops-custom-app

This document explains how this repository aligns with the standardized CI/CD template from `dm-nkp-gitops-custom-mcp-server`.

## What's Different in This Repo

### Build System
This repo uses **Buildpacks** instead of Dockerfile:
- Buildpacks: Cloud-native build system (Google Cloud Build, CNCF project)
- Dockerfile: Traditional containerization

**Impact**: Container image scanning uses buildpacks instead of Dockerfile.

### Trigger Strategy (CD)
This repo uses **direct push triggers** instead of `workflow_run`:
- **Current**: `on: push` with `if: github.event_name == 'push'`
- **Template**: `workflow_run` after CI succeeds

**Status**: ⚠️ TODO - Align with workflow_run pattern for quality gate

### Language Support
This repo is **Go 1.25** (custom-app uses newer version than MCP server Go 1.22)

**Impact**: Minimal - both use same security scanners.

## What's Now Aligned

### ✅ Security Scanning
All 7 vulnerability scanners now standardized:

| Scanner | Status | Notes |
|---------|--------|-------|
| CodeQL | ✅ Aligned | Same version (v3) |
| Trivy FS | ✅ Aligned | Standardized format |
| Dependency-Check | ✅ Aligned | OWASP CVE scanning |
| Gosec | ✅ Aligned | Go security issues |
| Grype | ✅ Aligned | Comprehensive scanning |
| Container Scan | ✅ Aligned | Using Buildpacks |
| License Check | ✅ Aligned | Compliance check |

**Results**: All uploaded to GitHub Security tab.

### ✅ Security Workflow Triggers
Both repos now have identical triggers:
```yaml
on:
  push:
    branches: [master, main, develop, dev]
  pull_request:
    branches: [master, main, develop, dev]
  schedule:
    - cron: '0 2 * * *'  # Daily at 2 AM UTC
```

### ✅ Environment Variables
Standardized format:
```yaml
env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository_owner }}/app-name
```

## Workflow Comparison

### CI Workflow
| Aspect | MCP Server | Custom App |
|--------|------------|------------|
| Trigger | push, pull_request | push, pull_request |
| Build | Dockerfile | Buildpacks |
| Tests | Go unit tests | Go unit tests |
| Lint | Make commands | Make commands |
| Status | ✅ Standardized | ✅ Standardized |

### CD Workflow
| Aspect | MCP Server | Custom App |
|--------|------------|------------|
| Trigger | workflow_run (after CI) | push (direct) |
| Build | Dockerfile | Buildpacks |
| Sign | Cosign v3.10.1 | Cosign v2.2.1 |
| Version | 0.0.0-branch-sha | 0.1.0-sha-{sha} |
| Status | ✅ Aligned | ⚠️ Partial |

### Security Workflow
| Aspect | MCP Server | Custom App |
|--------|------------|------------|
| Scanners | 7 (all) | 7 (now aligned) |
| Reporting | GitHub Security tab | GitHub Security tab |
| Schedule | Daily 2 AM UTC | Daily 2 AM UTC |
| Status | ✅ Aligned | ✅ Aligned |

## What Still Needs Alignment

### 1. CD Workflow Trigger (workflow_run)
**Current state**: CD triggers on direct push
**Should be**: CD triggers after CI succeeds (`workflow_run`)

**How to fix**:
Update `cd.yml` `on:` section to:
```yaml
on:
  workflow_run:
    workflows: ["CI"]
    types: [completed]
    branches: [master, main]
  push:
    tags:
      - 'v*'
```

**Benefit**: Quality gate - CD only runs if CI passes

### 2. Cosign Version Alignment
**Current state**: Custom app uses Cosign v2.2.1
**Standard is**: Cosign v3.10.1 (more stable)

**How to fix**:
Update `cd.yml` cosign-installer to:
```yaml
uses: sigstore/cosign-installer@v3.10.1
```

**Benefit**: Consistent security tooling across repos

### 3. Version Format
**Current state**: `0.1.0-sha-{sha}`
**Template uses**: `0.0.0-{branch}-{sha}`

**Why different**: This repo has explicit versions, MCP server uses prerelease format

**Recommendation**: Keep as-is OR align to template format for consistency

### 4. CD Buildpacks Configuration
**Note**: CD workflow successfully uses buildpacks - no changes needed

## How to Align Remaining Items

### Step 1: Update CD Workflow Trigger
Edit `.github/workflows/cd.yml`:
```yaml
on:
  workflow_run:
    workflows: ["CI"]
    types: [completed]
    branches: [master, main]
  push:
    tags:
      - 'v*'
```

### Step 2: Update Cosign Version
Edit `.github/workflows/cd.yml`:
```yaml
- uses: sigstore/cosign-installer@v3.10.1
  with:
    cosign-release: 'v2.6.1'
```

### Step 3: Optionally Align Version Format
If keeping explicit versioning, update version extraction in `cd.yml` to document why it differs.

## Summary of Changes

✅ **Completed**:
- Updated security.yml with all 7 CVE scanners
- Standardized security scan triggers
- Aligned environment variable format
- Added comprehensive documentation

⏳ **Recommended next**:
- Update CD to use workflow_run (quality gate)
- Align Cosign version to v3.10.1
- Document version strategy difference

## Verification Checklist

After completing alignment:
- [ ] Push to feature branch - CI runs
- [ ] Verify CI passes
- [ ] Push to master - CD waits for CI
- [ ] CD runs only after CI succeeds
- [ ] All artifacts signed
- [ ] Security scans in GitHub Security tab
- [ ] All 7 scanners show results

## Related Documentation

- `CI_CD_TEMPLATE.md` - Universal template
- `CI_CD_CONSISTENCY.md` - Consistency guide
- `CI_CD_ALIGNMENT_NOTES.md` - This file
- `DELIVERABLES.md` - What was delivered

## Next Steps

1. Review this alignment document
2. Decide on workflow_run migration (recommended)
3. Update CD workflow if agreed
4. Test on feature branch
5. Merge to master
6. Verify all workflows succeed

## Questions?

Refer to:
- `CI_CD_CONSISTENCY.md` for standards
- `CI_CD_TEMPLATE.md` for complete setup
- MCP Server repo for reference implementation
