# This Justfile contains rules/targets/scripts/commands that are used when
# developing. Unlike a Makefile, running `just <cmd>` will always invoke
# that command. For more information, see https://github.com/casey/just
#
#
# this setting will allow passing arguments through to tasks, see the docs here
# https://just.systems/man/en/chapter_24.html#positional-arguments
set positional-arguments

# print all available commands by default
help:
  @just --list

# run the test suite
test *args='./...':
  go test "$@"

# Build the repository-defined linter (dependencies and compilation are cached).
lint-build:
  GOTOOLCHAIN=go1.26.9 go -C tools/lint build -trimpath -o ../../bin/glint .

# Lint and apply available fixes. Pass package patterns or flags to lint-go.
lint *args:
  @just lint-go "$@"

lint-go *args='./...': lint-build
  tools/lint/run -fix "$@"

# CI-style lint without modifying sources.
lint-check: lint-build
  tools/lint/run ./...
