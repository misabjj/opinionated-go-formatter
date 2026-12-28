# Changelog

## v0.8.5

- Separate a multiline composite literal assignment from the next statement
  with a blank line. Keep single-line literals compact.

## v0.8.4

- Remove blank lines between consecutive call arguments while preserving
  spacing around intervening comments.

## v0.8.3

- Expand nonempty one-line functions and methods. Separate consecutive
  declarations with a blank line and keep documentation with its function.

## v0.8.2

- Keep a leading loop directly below `case` and `default` in switches and
  selects. Keep the blank line before a loop that follows another statement.

## v0.8.1

- Expand and align keyed fields when a nested literal omits its type,
  including struct elements in slices, arrays, and maps.

## v0.8.0

- **Breaking change.** Removed the module-root command. Install `ogofmt` with
  `go install github.com/misabjj/opinionated-go-formatter/cmd/ogofmt@latest`
  and update scripts to use `ogofmt`. Existing `ogfmt.json` files still work.

## v0.7.0

- Install the shorter `ogofmt` command with
  `go install github.com/misabjj/opinionated-go-formatter/cmd/ogofmt@latest`.
  The original command remains available for existing scripts. Both commands
  and the VS Code extension continue to use `ogfmt.json`.

## v0.6.0

- Configure `maxWidth` and `indentSize` in `ogfmt.json` for the CLI and VS Code.
  Existing projects keep tabs and an 80-column target unless configured.
- Create a starter file with `opinionated-go-formatter init` or the VS Code
  command **Opinionated Go Formatter: Initialize Configuration**. Both use
  80 columns and four spaces and protect existing configurations.

## v0.5.11

- Separate adjacent cases with a blank line even when each case contains
  just one short assignment.

## v0.5.10

- Add a blank line before a `for` or `for range` loop that starts a clause
  in a switch or select.

## v0.5.9

- Separate control-flow blocks from neighboring statements on both sides.
  Keep `else` attached to its `if` and preserve spacing around data literals.

## v0.5.8

- Keep adjacent switch cases together when each contains one single-line
  assignment. Keep the extra indentation for labels and bodies.

## v0.5.7

- Add one blank line before `if`, `for` and `for range` after another statement.
- Separate consecutive `case` and `default` clauses in switches and selects.
  Keep the first clause next to the opening brace.

## v0.5.6

- Insert one blank line before a switch or type switch when it follows
  another statement in the same block.

## v0.5.5

- Remove blank lines immediately after the opening brace of multiline
  composite literals. Keep blank lines between groups of fields or elements.

## v0.5.4

- Remove blank lines immediately after `case` and `default` labels in
  switches and select statements, including multiline labels.

## v0.5.3

- Remove blank lines before closing braces in statement blocks. Preserve
  spacing before returns and the final newline of editor selections.

## v0.5.2

- Remove blank lines immediately inside Go statement blocks, including
  error guards. Keep the blank line before the guard.

## v0.5.1

- Remove blank lines immediately inside functions, methods and callbacks.
  Preserve blank lines inside raw strings and multiline comments.

## v0.5.0

- Add a VS Code extension with a bundled formatter for macOS, Linux and Windows.
- Support format on save, project exclusions, error spacing and JSON completion.

## v0.4.0

- Read project exclusions from `ogfmt.json` for directories and explicit paths.
- Support `--stdin-filepath` and preserve ignored editor input byte for byte.

## v0.3.0

- Wrap Go files and snippets at 80 columns with four-column tab stops.
- Split long double-quoted messages at spaces, preserving their value.

## v0.2.1

- Separate wrapped call chains from neighboring statements with one blank line, including in snippets. Adjacent chains share a single blank line.

## v0.2.0

- Split chains of three or more method calls after each dot. Calls inside arguments are evaluated separately for line wrapping.
- Apply expansion rules to Go snippets read from stdin.

## v0.1.1

- Expand named map literals with string keys, including `db.Values` inside function calls. Empty literals and numeric index literals keep their existing layout.

## v0.1.0

- Initial release with indented switch cases, multiline callbacks and keyed literals, configurable error spacing, and parallel directory formatting.
