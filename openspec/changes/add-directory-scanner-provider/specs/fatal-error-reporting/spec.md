# Spec Delta

## Purpose

Defines how a provider reports a condition that prevents a faithful analysis: it publishes a fatal error fact on the shared blackboard so other participants can react.

## ADDED Requirements

### Requirement: Fatal conditions are published as facts

A provider that hits a condition preventing a faithful result SHALL post a fatal error fact that identifies the provider and gives an actionable message, then keep processing other inputs. It SHALL NOT return the condition as an error from its subscription.

#### Scenario: Provider reports a fatal condition

- **WHEN** the directory scanner cannot scan a root
- **THEN** a fatal error fact with provider `directoryscanner` and a message naming the root is posted
- **AND** the scanner goes on processing other roots

### Requirement: Fatal error source is identifiable

The `internal/fact` package SHALL define a well-known source-name constant for the directory scanner's fatal-error source, and the scanner SHALL publish fatal errors through that source. Other producers of fatal errors SHALL use distinct source names and constants.

#### Scenario: Consumers observe the scanner's fatal-error completion

- **WHEN** the scanner has finished processing all roots
- **THEN** consumers waiting on its well-known fatal-error source observe its completion boundary after its fatal-error facts

### Requirement: Fatal error facts are value-comparable

A fatal error fact SHALL contain only a provider name and a message, both plain text, so identical reports compare equal.

#### Scenario: Duplicate reports are identical

- **WHEN** the same provider reports the same message twice
- **THEN** the two fatal error facts are equal
