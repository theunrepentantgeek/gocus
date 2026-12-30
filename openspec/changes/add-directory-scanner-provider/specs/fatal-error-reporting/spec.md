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

### Requirement: Fatal error facts are value-comparable

A fatal error fact SHALL contain only a provider name and a message, both plain text, so identical reports compare equal.

#### Scenario: Duplicate reports are identical

- **WHEN** the same provider reports the same message twice
- **THEN** the two fatal error facts are equal
