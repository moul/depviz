#!/usr/bin/env bash
# Bazel workspace status: the version that x_defs stamps into //cmd/depviz.
# --abbrev=12: the default length depends on how many objects the clone has.
# STABLE_ keys are part of the action key, so a new tag or commit relinks.
v="$(git describe --tags --always --dirty --abbrev=12 2>/dev/null)"
echo "STABLE_GIT_VERSION ${v:-unknown}"
