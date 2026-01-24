# Documentation Structure

Complete documentation for dm-nkp-gitops-custom-app organized by topic area. With 109+ markdown files, the structure helps you find what you need quickly.

## Quick Navigation

### 🚀 [01-QUICKSTART/](./01-QUICKSTART/) - Start Here
First steps, quick guides, and setup summaries.

- **[README.md](./01-QUICKSTART/README.md)** - Project overview
- **[QUICK_START.md](./01-QUICKSTART/QUICK_START.md)** - Get started in 5 minutes
- **[README_OBSERVABILITY.md](./01-QUICKSTART/README_OBSERVABILITY.md)** - Observability quick intro
- **[ACCESS_INSTRUCTIONS.md](./01-QUICKSTART/ACCESS_INSTRUCTIONS.md)** - How to access the system
- **[COMPLETE_SETUP_SUMMARY.md](./01-QUICKSTART/COMPLETE_SETUP_SUMMARY.md)** - Full setup overview
- **[SETUP_COMPLETE.md](./01-QUICKSTART/SETUP_COMPLETE.md)** - Setup verification

---

### 🚀 [02-CI_CD/](./02-CI_CD/) - Continuous Integration & Deployment
GitHub Actions, artifact signing, and pipeline automation.

**Setup & Configuration:**
- **[CI_CD_TEMPLATE.md](./02-CI_CD/CI_CD_TEMPLATE.md)** - CI/CD template for your projects
- **[cicd-pipeline.md](./02-CI_CD/cicd-pipeline.md)** - Pipeline overview
- **[cicd-checklist.md](./02-CI_CD/cicd-checklist.md)** - Pre-deployment checklist

**GitHub Actions:**
- **[github-actions-reference.md](./02-CI_CD/github-actions-reference.md)** - Actions reference
- **[github-actions-setup.md](./02-CI_CD/github-actions-setup.md)** - Setup guide
- **[github-actions-summary.md](./02-CI_CD/github-actions-summary.md)** - Summary

**Artifact Management:**
- **[image-signing.md](./02-CI_CD/image-signing.md)** - Docker image signing with Cosign
- **[commit-signing.md](./02-CI_CD/commit-signing.md)** - Git commit signing
- **[ghcr-artifacts.md](./02-CI_CD/ghcr-artifacts.md)** - GHCR artifact management
- **[local-testing-signing.md](./02-CI_CD/local-testing-signing.md)** - Test signing locally

**Repository Management:**
- **[dependabot-auto-merge.md](./02-CI_CD/dependabot-auto-merge.md)** - Auto-merge Dependabot updates
- **[branch-protection.md](./02-CI_CD/branch-protection.md)** - Branch protection rules
- **[openssf-scorecard.md](./02-CI_CD/openssf-scorecard.md)** - Security scorecard

**Consistency:**
- **[CI_CD_ALIGNMENT_NOTES.md](./02-CI_CD/CI_CD_ALIGNMENT_NOTES.md)** - Alignment with other repos
- **[CI_CD_CONSISTENCY.md](./02-CI_CD/CI_CD_CONSISTENCY.md)** - Consistency guidelines

---

### 🚢 [03-DEPLOYMENT/](./03-DEPLOYMENT/) - Deployment & Infrastructure
Helm charts, Kubernetes, and production deployment.

**Core Deployment:**
- **[DEPLOYMENT_GUIDE.md](./03-DEPLOYMENT/DEPLOYMENT_GUIDE.md)** - Full deployment guide
- **[deployment.md](./03-DEPLOYMENT/deployment.md)** - Deployment procedures
- **[helm-deployment.md](./03-DEPLOYMENT/helm-deployment.md)** - Helm chart deployment
- **[NKP_DEPLOYMENT.md](./03-DEPLOYMENT/NKP_DEPLOYMENT.md)** - NKP-specific deployment

**Helm & Configuration:**
- **[HELM_CHART_INSTALLATION_REFERENCE.md](./03-DEPLOYMENT/HELM_CHART_INSTALLATION_REFERENCE.md)** - Helm installation
- **[manifests-vs-helm.md](./03-DEPLOYMENT/manifests-vs-helm.md)** - Helm vs raw manifests

**Infrastructure:**
- **[lets-encrypt-gateway-api-setup.md](./03-DEPLOYMENT/lets-encrypt-gateway-api-setup.md)** - SSL/TLS setup
- **[gateway-api-path-based-routing.md](./03-DEPLOYMENT/gateway-api-path-based-routing.md)** - Routing configuration

**Dependencies:**
- **[PLATFORM_DEPENDENCIES.md](./03-DEPLOYMENT/PLATFORM_DEPENDENCIES.md)** - Platform requirements
- **[PLATFORM_HELM_CHART_DEPENDENCIES.md](./03-DEPLOYMENT/PLATFORM_HELM_CHART_DEPENDENCIES.md)** - Helm dependencies

---

### 📊 [04-OBSERVABILITY/](./04-OBSERVABILITY/) - Monitoring & Observability (LARGEST SECTION)
Observability stack with OpenTelemetry, Grafana, and Loki.

**Observability Stack Overview:**
- **[OBSERVABILITY_STACK_COMPLETE.md](./04-OBSERVABILITY/OBSERVABILITY_STACK_COMPLETE.md)** - Full stack guide
- **[OBSERVABILITY_STACK_CLARIFICATION.md](./04-OBSERVABILITY/OBSERVABILITY_STACK_CLARIFICATION.md)** - Architecture clarification
- **[OBSERVABILITY_COMPLETE.md](./04-OBSERVABILITY/OBSERVABILITY_COMPLETE.md)** - Complete setup
- **[observability-setup.md](./04-OBSERVABILITY/observability-setup.md)** - Setup guide
- **[observability-quick-reference.md](./04-OBSERVABILITY/observability-quick-reference.md)** - Quick reference

**OpenTelemetry & OTEL:**
- **[OPENTELEMETRY_QUICK_START.md](./04-OBSERVABILITY/OPENTELEMETRY_QUICK_START.md)** - Quick start
- **[OPENTELEMETRY_OPERATOR_COMPONENTS.md](./04-OBSERVABILITY/OPENTELEMETRY_OPERATOR_COMPONENTS.md)** - Components
- **[opentelemetry-workflow.md](./04-OBSERVABILITY/opentelemetry-workflow.md)** - Workflow
- **[opentelemetry-standard-practices.md](./04-OBSERVABILITY/opentelemetry-standard-practices.md)** - Best practices
- **[opentelemetry-quick-reference.md](./04-OBSERVABILITY/opentelemetry-quick-reference.md)** - Reference
- **[otel-collector-multiple-receivers.md](./04-OBSERVABILITY/otel-collector-multiple-receivers.md)** - Collector setup
- **[otlp-grpc-vs-http.md](./04-OBSERVABILITY/otlp-grpc-vs-http.md)** - Protocol comparison
- **[otlp-logs-standard-approach.md](./04-OBSERVABILITY/otlp-logs-standard-approach.md)** - Logs standard

**Grafana:**
- **[GRAFANA_DASHBOARDS_COMPLETE.md](./04-OBSERVABILITY/GRAFANA_DASHBOARDS_COMPLETE.md)** - Complete guide
- **[GRAFANA_DASHBOARDS_SETUP.md](./04-OBSERVABILITY/GRAFANA_DASHBOARDS_SETUP.md)** - Setup
- **[GRAFANA_BEGINNER_GUIDE.md](./04-OBSERVABILITY/GRAFANA_BEGINNER_GUIDE.md)** - Beginner guide
- **[grafana.md](./04-OBSERVABILITY/grafana.md)** - Grafana reference
- **[grafana-dashboard-queries.md](./04-OBSERVABILITY/grafana-dashboard-queries.md)** - Query reference
- **[grafana-dashboard-fixes.md](./04-OBSERVABILITY/grafana-dashboard-fixes.md)** - Troubleshooting

**Logging Operator:**
- **[logging-operator-setup.md](./04-OBSERVABILITY/logging-operator-setup.md)** - Setup
- **[logging-operator-fixes.md](./04-OBSERVABILITY/logging-operator-fixes.md)** - Troubleshooting
- **[LOGGING_OPERATOR_EXPLANATION.md](./04-OBSERVABILITY/LOGGING_OPERATOR_EXPLANATION.md)** - Explanation
- **[LOGGING_OPERATOR_DEFAULT_BEHAVIOR.md](./04-OBSERVABILITY/LOGGING_OPERATOR_DEFAULT_BEHAVIOR.md)** - Behavior
- **[LOGGING_OPERATOR_AND_PLATFORM_DEPENDENCIES.md](./04-OBSERVABILITY/LOGGING_OPERATOR_AND_PLATFORM_DEPENDENCIES.md)** - Dependencies
- **[LOGGING_OPERATOR_AND_PLATFORM_DEPENDENCIES_SUMMARY.md](./04-OBSERVABILITY/LOGGING_OPERATOR_AND_PLATFORM_DEPENDENCIES_SUMMARY.md)** - Summary

**Logs & Traces:**
- **[stdout-stderr-logs-to-loki.md](./04-OBSERVABILITY/stdout-stderr-logs-to-loki.md)** - Stdout/stderr to Loki
- **[capturing-stdout-stderr-with-otel.md](./04-OBSERVABILITY/capturing-stdout-stderr-with-otel.md)** - Capture logs with OTEL
- **[capturing-stdout-stderr-implementation.md](./04-OBSERVABILITY/capturing-stdout-stderr-implementation.md)** - Implementation details
- **[filelog-filtering-scope.md](./04-OBSERVABILITY/filelog-filtering-scope.md)** - Log filtering
- **[DUPLICATE_LOG_COLLECTION.md](./04-OBSERVABILITY/DUPLICATE_LOG_COLLECTION.md)** - Avoid duplicates

**Architecture:**
- **[WHY_SEPARATE_OBSERVABILITY_STACK.md](./04-OBSERVABILITY/WHY_SEPARATE_OBSERVABILITY_STACK.md)** - Architecture rationale
- **[why-otel-collector-not-enough-for-logs.md](./04-OBSERVABILITY/why-otel-collector-not-enough-for-logs.md)** - Design decisions
- **[metrics.md](./04-OBSERVABILITY/metrics.md)** - Metrics reference

**Images:**
- **[images/](./04-OBSERVABILITY/images/)** - Grafana dashboards screenshots

---

### 🔧 [05-INFRASTRUCTURE/](./05-INFRASTRUCTURE/) - Setup & Configuration
Infrastructure setup, tools, and environment configuration.

- **[buildpacks.md](./05-INFRASTRUCTURE/buildpacks.md)** - Cloud Native Buildpacks
- **[PACK_BUILD_OPTIMIZATION.md](./05-INFRASTRUCTURE/PACK_BUILD_OPTIMIZATION.md)** - Pack optimization
- **[pre-commit-setup.md](./05-INFRASTRUCTURE/pre-commit-setup.md)** - Pre-commit hooks
- **[pat-setup.md](./05-INFRASTRUCTURE/pat-setup.md)** - Personal access token setup
- **[nodejs-setup.md](./05-INFRASTRUCTURE/nodejs-setup.md)** - Node.js setup
- **[golangci-lint-setup.md](./05-INFRASTRUCTURE/golangci-lint-setup.md)** - Linter setup
- **[FIX_GO_INSTALLATION.md](./05-INFRASTRUCTURE/FIX_GO_INSTALLATION.md)** - Go installation fixes
- **[GO_FIX_INSTRUCTIONS.md](./05-INFRASTRUCTURE/GO_FIX_INSTRUCTIONS.md)** - Go fixes

---

### ✅ [06-TESTING/](./06-TESTING/) - Testing & Verification
E2E testing, verification, and quality assurance.

**E2E Testing:**
- **[E2E_QUICK_REFERENCE.md](./06-TESTING/E2E_QUICK_REFERENCE.md)** - Quick reference
- **[RUNNING_E2E_TESTS.md](./06-TESTING/RUNNING_E2E_TESTS.md)** - How to run tests
- **[RUNNING_E2E_TESTS_LOCALLY.md](./06-TESTING/RUNNING_E2E_TESTS_LOCALLY.md)** - Local testing
- **[E2E_DEMO.md](./06-TESTING/E2E_DEMO.md)** - Demo walkthrough
- **[E2E_TESTING_UPDATE.md](./06-TESTING/E2E_TESTING_UPDATE.md)** - Updates
- **[E2E_UPDATE_SUMMARY.md](./06-TESTING/E2E_UPDATE_SUMMARY.md)** - Summary

**Verification & Quality:**
- **[verification.md](./06-TESTING/verification.md)** - Verification procedures
- **[testing.md](./06-TESTING/testing.md)** - Testing guide
- **[verify-grafana-dashboards.md](./06-TESTING/verify-grafana-dashboards.md)** - Dashboard verification
- **[production-ready-checklist.md](./06-TESTING/production-ready-checklist.md)** - Production checklist

---

### 🔐 [06-SECURITY/](./06-SECURITY/) - Security Scanning
Security scanning workflow and vulnerability detection.

- **[SECURITY_SCANNING_WORKFLOW.md](./06-SECURITY/SECURITY_SCANNING_WORKFLOW.md)** - Complete guide to security.yaml workflow and scanners

---

### 🔧 [07-TROUBLESHOOTING/](./07-TROUBLESHOOTING/) - Debugging & Troubleshooting
Troubleshooting guides for common issues.

- **[TROUBLESHOOTING.md](./07-TROUBLESHOOTING/TROUBLESHOOTING.md)** - Main troubleshooting guide
- **[troubleshooting-logs-traces.md](./07-TROUBLESHOOTING/troubleshooting-logs-traces.md)** - Logs & traces troubleshooting
- **[KIND_METALLB_LIMITATIONS.md](./07-TROUBLESHOOTING/KIND_METALLB_LIMITATIONS.md)** - Kind/Metallb issues
- **[markdownlint-fixes.md](./07-TROUBLESHOOTING/markdownlint-fixes.md)** - Markdown linting
- **[HEALTH_ENDPOINTS_EXPLAINED.md](./07-TROUBLESHOOTING/HEALTH_ENDPOINTS_EXPLAINED.md)** - Health checks
- **[MIGRATION_SUMMARY.md](./07-TROUBLESHOOTING/MIGRATION_SUMMARY.md)** - Migration info

---

### 📚 [08-LEARNING/](./08-LEARNING/) - Learning Resources
Educational guides and reference materials.

- **[agents.md](./08-LEARNING/agents.md)** - AI agents guide
- **[development.md](./08-LEARNING/development.md)** - Development guide
- **[workflow.md](./08-LEARNING/workflow.md)** - Workflow patterns
- **[blog-otel-observability.md](./08-LEARNING/blog-otel-observability.md)** - Blog: OpenTelemetry observability
- **[model-repository-template.md](./08-LEARNING/model-repository-template.md)** - Repository template
- **[why-no-agent-needed.md](./08-LEARNING/why-no-agent-needed.md)** - Architecture explanation
- **[REPLICATION_CHECKLIST.md](./08-LEARNING/REPLICATION_CHECKLIST.md)** - Replication guide
- **[COMPLETE_WORKFLOW.md](./08-LEARNING/COMPLETE_WORKFLOW.md)** - Complete workflow

---

### 📋 [09-GOVERNANCE/](./09-GOVERNANCE/) - Repository Governance
Repository management and governance.

- **[security.md](./09-GOVERNANCE/security.md)** - Security policies
- **[github-roles.md](./09-GOVERNANCE/github-roles.md)** - GitHub roles

---

### 📖 [10-REFERENCE/](./10-REFERENCE/) - Reference & Architecture
Reference materials and architecture decisions.

**Reference:**
- **[DOCUMENTATION_CONSOLIDATION.md](./10-REFERENCE/DOCUMENTATION_CONSOLIDATION.md)** - Consolidation notes
- **[DOCUMENTATION_ORGANIZATION.md](./10-REFERENCE/DOCUMENTATION_ORGANIZATION.md)** - Organization notes
- **[NKP_COMPATIBILITY_CHECK.md](./10-REFERENCE/NKP_COMPATIBILITY_CHECK.md)** - NKP compatibility
- **[NAMESPACE_PLATFORM_FOOTPRINT_DASHBOARD.md](./10-REFERENCE/NAMESPACE_PLATFORM_FOOTPRINT_DASHBOARD.md)** - Namespace dashboard

**Media & Recording:**
- **[VIDEO_DEMO_SCRIPT.md](./10-REFERENCE/VIDEO_DEMO_SCRIPT.md)** - Demo script
- **[VIDEO_RECORDING_CHECKLIST.md](./10-REFERENCE/VIDEO_RECORDING_CHECKLIST.md)** - Recording checklist

**Architecture Decision Records:**
- **[adr/](./10-REFERENCE/adr/)** - ADR directory
  - 0001 - Record architecture decisions
  - 0002 - Use Cloud Native Buildpacks
  - 0003 - Immutable versioning
  - 0004 - Registry path separation

---

## Documentation by Use Case

### I'm New Here
1. Start with [01-QUICKSTART/README.md](./01-QUICKSTART/README.md)
2. Read [01-QUICKSTART/QUICK_START.md](./01-QUICKSTART/QUICK_START.md)
3. Explore [01-QUICKSTART/README_OBSERVABILITY.md](./01-QUICKSTART/README_OBSERVABILITY.md)

### I'm Setting Up CI/CD
1. [02-CI_CD/CI_CD_TEMPLATE.md](./02-CI_CD/CI_CD_TEMPLATE.md) - Copy template
2. [02-CI_CD/cicd-pipeline.md](./02-CI_CD/cicd-pipeline.md) - Understand pipeline
3. [02-CI_CD/github-actions-setup.md](./02-CI_CD/github-actions-setup.md) - Setup actions

### I'm Deploying to Production
1. [03-DEPLOYMENT/DEPLOYMENT_GUIDE.md](./03-DEPLOYMENT/DEPLOYMENT_GUIDE.md) - Full guide
2. [06-TESTING/production-ready-checklist.md](./06-TESTING/production-ready-checklist.md) - Checklist
3. [09-GOVERNANCE/security.md](./09-GOVERNANCE/security.md) - Security

### I'm Setting Up Observability
1. [04-OBSERVABILITY/OBSERVABILITY_STACK_COMPLETE.md](./04-OBSERVABILITY/OBSERVABILITY_STACK_COMPLETE.md) - Full guide
2. [04-OBSERVABILITY/OPENTELEMETRY_QUICK_START.md](./04-OBSERVABILITY/OPENTELEMETRY_QUICK_START.md) - OTEL start
3. [04-OBSERVABILITY/GRAFANA_DASHBOARDS_SETUP.md](./04-OBSERVABILITY/GRAFANA_DASHBOARDS_SETUP.md) - Grafana

### I'm Debugging Issues
1. [07-TROUBLESHOOTING/TROUBLESHOOTING.md](./07-TROUBLESHOOTING/TROUBLESHOOTING.md) - Main guide
2. [07-TROUBLESHOOTING/troubleshooting-logs-traces.md](./07-TROUBLESHOOTING/troubleshooting-logs-traces.md) - Logs troubleshooting
3. [04-OBSERVABILITY/grafana-dashboard-fixes.md](./04-OBSERVABILITY/grafana-dashboard-fixes.md) - Dashboard issues

### I'm Running E2E Tests
1. [06-TESTING/RUNNING_E2E_TESTS.md](./06-TESTING/RUNNING_E2E_TESTS.md) - How to run
2. [06-TESTING/E2E_QUICK_REFERENCE.md](./06-TESTING/E2E_QUICK_REFERENCE.md) - Quick ref
3. [06-TESTING/RUNNING_E2E_TESTS_LOCALLY.md](./06-TESTING/RUNNING_E2E_TESTS_LOCALLY.md) - Local testing

---

## Folder Organization

```
docs/
├── 01-QUICKSTART/         (6 files)  - Entry point
├── 02-CI_CD/              (18 files) - Pipelines & artifacts
├── 03-DEPLOYMENT/         (10 files) - Helm & Kubernetes
├── 04-OBSERVABILITY/      (39 files) - Largest section (otel, grafana, logging)
├── 05-INFRASTRUCTURE/     (8 files)  - Setup & tools
├── 06-SECURITY/           (1 file)   - Security scanning workflow
├── 06-TESTING/            (10 files) - E2E & verification
├── 07-TROUBLESHOOTING/    (6 files)  - Debugging guides
├── 08-LEARNING/           (8 files)  - Educational resources
├── 09-GOVERNANCE/         (2 files)  - Security & governance
└── 10-REFERENCE/          (6+ files) - ADR & meta docs
```

---

## Documentation Stats

- **Total Docs:** 109+ markdown files
- **Organized into:** 10 categories
- **Largest Category:** 04-OBSERVABILITY (39 files)
- **Status:** Complete and organized ✅

---

## Quick Search

| Need | File |
|------|------|
| Getting started | [01-QUICKSTART/QUICK_START.md](./01-QUICKSTART/QUICK_START.md) |
| CI/CD setup | [02-CI_CD/CI_CD_TEMPLATE.md](./02-CI_CD/CI_CD_TEMPLATE.md) |
| Deployment | [03-DEPLOYMENT/DEPLOYMENT_GUIDE.md](./03-DEPLOYMENT/DEPLOYMENT_GUIDE.md) |
| Observability | [04-OBSERVABILITY/OBSERVABILITY_STACK_COMPLETE.md](./04-OBSERVABILITY/OBSERVABILITY_STACK_COMPLETE.md) |
| Setup tools | [05-INFRASTRUCTURE/pre-commit-setup.md](./05-INFRASTRUCTURE/pre-commit-setup.md) |
| E2E testing | [06-TESTING/RUNNING_E2E_TESTS.md](./06-TESTING/RUNNING_E2E_TESTS.md) |
| Troubleshooting | [07-TROUBLESHOOTING/TROUBLESHOOTING.md](./07-TROUBLESHOOTING/TROUBLESHOOTING.md) |
| Architecture | [10-REFERENCE/adr/](./10-REFERENCE/adr/) |
