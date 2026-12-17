<a name="unreleased"></a>
## [Unreleased]

### Routine

- Update current development version


<a name="v0.3.0"></a>
## [v0.3.0] - 2026-12-17
### Bug Fixes

- Create the GitHub release with write permission and align GitHub Actions
- Retry signature and Rekor lookups in the release workflow
- Bump golang.org/x/net to v0.62.0
- repair make bundle and refresh generated manifests

### Routine

- Cache CI tools by version
- Bump Go to 1.27.3
- bump Go to 1.26.9
- align chart version, CI checks and operator-sdk pin
- bump github.com/google/cel-go
- align commit message format
- bump google.golang.org/grpc
- downgrade tektoncd/pipeline to v1.6.2 LTS
- bump github.com/tektoncd/pipeline
- Bump the go_modules group across 1 directory with 2 updates
- support Jira-prefixed CHANGELOG format
- remove PR title length validation
- validate commit title length and format
- Bump Go to 1.25.8 and update dependencies
- Bump go.opentelemetry.io/otel/sdk
- Update Operator SDK from v1.39.2 to v1.42.0 ([#46](https://github.com/KubeRocketCI/tekton-custom-task/issues/46))
- Remove advanced CodeQL workflow ([#42](https://github.com/KubeRocketCI/tekton-custom-task/issues/42))
- Align configuration for the PR review ([#42](https://github.com/KubeRocketCI/tekton-custom-task/issues/42))
- Update krci-ai and update oauth2 ([#42](https://github.com/KubeRocketCI/tekton-custom-task/issues/42))
- Update KubeRocketAI ([#39](https://github.com/KubeRocketCI/tekton-custom-task/issues/39))
- Setup KubeRocketAI ([#39](https://github.com/KubeRocketCI/tekton-custom-task/issues/39))
- Allow overriding securityContext ([#37](https://github.com/KubeRocketCI/tekton-custom-task/issues/37))
- Bump CodeQL version
- Align github templates
- Add multi-architecture build support ([#33](https://github.com/KubeRocketCI/tekton-custom-task/issues/33))
- Bump golang.org/x/net in the go_modules group
- Bump GitHub Actions runner image to 22.04([#30](https://github.com/KubeRocketCI/tekton-custom-task/issues/30))
- Update current development version ([#28](https://github.com/KubeRocketCI/tekton-custom-task/issues/28))

### Documentation

- add CLAUDE.md with repository guidance


<a name="v0.2.0"></a>
## [v0.2.0] - 2025-04-03
### Routine

- Bump golang.org/x/net in the go_modules group
- Update operator-sdk and golang version ([#25](https://github.com/KubeRocketCI/tekton-custom-task/issues/25))
- Add ImagePullSecrets field support ([#23](https://github.com/KubeRocketCI/tekton-custom-task/issues/23))
- Bump golang.org/x/net in the go_modules group
- Update README.md template


<a name="v0.1.0"></a>
## [v0.1.0] - 2024-11-11
### Features

- Extend ApprovalTask with approval details
- Add ApprovalTask description support

### Bug Fixes

- Set correct image name in release action
- Update dependencies and Makefile files

### Routine

- Add changelog generator
- Update Chart.yaml documentation
- Add templates for github issues
- Update dependabot.yml
- Align version
- Update dependencies and add cache for packages

### Documentation

- Update documentation
- Update documentation


<a name="v0.0.1"></a>
## v0.0.1 - 2024-10-27

[Unreleased]: https://github.com/KubeRocketCI/tekton-custom-task/compare/v0.3.0...HEAD
[v0.3.0]: https://github.com/KubeRocketCI/tekton-custom-task/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/KubeRocketCI/tekton-custom-task/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/KubeRocketCI/tekton-custom-task/compare/v0.0.1...v0.1.0
