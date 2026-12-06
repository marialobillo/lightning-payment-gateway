# Spec Delta

## Purpose

Makes sure every pull request is built, vetted and tested automatically, so broken code is seen before it is merged.

## ADDED Requirements

### Requirement: CI runs on every pull request
A GitHub Actions workflow SHALL run `make check` (build, vet, test with `-race`, and a gofmt check) on every pull request.

#### Scenario: Pull request opened
- **WHEN** a pull request is opened or updated
- **THEN** the workflow runs build, vet, test and the format check

### Requirement: A failing check fails the PR
If any of build, vet, test or the format check fails, the workflow MUST end as failed.

#### Scenario: Test fails
- **WHEN** a test fails in the pull request
- **THEN** the workflow status is failed

### Requirement: README shows CI status
The README SHALL show a badge with the status of the CI workflow.

#### Scenario: Badge in README
- **WHEN** someone opens the README on GitHub
- **THEN** a badge shows if the latest CI run passed or failed
