# Coding standards

## Development workflow

- Run development and verification commands through `./dev.sh -c command args...`.
  Pass a single quoted command string when you need shell syntax, such as
  `./dev.sh -c "go build ./... && go vet ./..."`.
  It installs tools pinned in `.devcontainer/install-dependencies.sh` and
  `.devcontainer/.custom-gcl.yml` locally
  under `tools/`, without changing global Go or Git configuration.
- `./dev.sh -c task ci` runs gofumpt, vet, custom golangci-lint and the full
  test suite once. Test results go to `out/junit.xml` for the CI reporter.
  Checks do not modify source; formatting, lint fixes and modernization are
  separate, explicit Task commands.
- The lint gate uses the broad checks, thresholds, and exclusions in
  `.golangci.yml`, including the custom NilAway analyzer. Fix violations rather
  than weakening the gate; use specific, explained suppressions only when a fix
  would require serious refactoring.
- Follow idiomatic Go and the patterns in the file being changed. Let gofumpt
  determine layout. Prefer straightforward statements, typed interfaces and
  meaningful locals over dense expressions or unnecessary casts.
- When table entries contain values with distinct roles, define the table in a
  named variable and use keyed struct fields rather than positional array
  elements. Keep slices for genuinely ordered values such as command arguments.
- Wrap errors with actionable context using `eris.Wrap` or `eris.Wrapf` to
  preserve their identity and capture stack traces.
  Never silently turn uncertainty, failed discovery or output errors into
  successful emptiness or a broader test run.

## Architecture and ownership

- Use the blackboard API directly for fact storage, lookup, and coordination.
  Before adding an abstraction around it, identify the concrete responsibility
  not already provided by blackboard and why direct use is insufficient; do
  not introduce wrappers merely to reduce repetition or anticipate future
  needs. If a capability belongs in blackboard, raise it there rather than
  establishing a competing application-level abstraction. Address repeated
  work at its source rather than hiding duplicate results at the publication
  boundary.
- Keep comparison, semantic evidence, configured policy, selection and
  execution responsibilities separate. Preserve raw evidence and provenance
  independently of policy; package imports alone are not declaration edges.
- Use Go tooling and `dave/dst` for semantic source evidence. Keep current and
  baseline observations distinct, and production and test variants explicit.
  Only the current inventory supplies runnable tests.
- Published blackboard facts are immutable. Each invocation owns its board,
  indexes, jobs and processes. Register consumers before publishing; track
  descendants and declare named input and output sources before publication.
  Blackboard tracks completion for each consumer across all declared sources.
  Use drained, validated stage results for absence-based decisions; closing
  sources for one type does not join other consumers or owned jobs.
- Baseline loading must not change the user's checkout or index. Fingerprint
  mutable inputs before output and execution, including supported external
  workspace and local replacement inputs.
- Keep selection and execution exact. Caller restrictions may remove affected
  tests, never introduce unaffected ones. Fail when a faithful projection
  cannot be established; do not guess dynamic names or execute bodies without
  an explicit supported discovery contract.

## Testing and measurements

Use executable Gherkin scenarios with strict `godog` for externally observable
behavior, supported by focused Go tests. Agree expected outcomes and drive
changes through red, green and refactor against the real implementation.
Keep scenarios independent and written in the project's domain language.
Failure cases must assert the expected diagnostic as well as nonzero status.

Follow existing assertion and table-test patterns. Separate setup checks from
the behavior under test, and split independent behaviors into named tests or
subtests. Prefer real temporary Git/Go fixtures, synchronize readiness instead
of sleeping, and distinguish discovery/setup from actual selected test bodies.
