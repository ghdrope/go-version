# Settings for the shared Makefile, .make/go.mk: a copy of
# https://github.com/ghdrope/templates-ci/blob/main/make/go.mk.
# Don't edit .make/go.mk here; update it with `make update-go-mk`.
# Run `make help` to list the targets.

PROJECT_NAME := go-version
MIN_COVERAGE := 70.0
BUILD_PATH := .
# go-version is the package the build information is injected into, so there is nothing to inject
LDFLAGS :=

include .make/go.mk
