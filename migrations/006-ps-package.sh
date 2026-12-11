#!/usr/bin/env bash
#
# 006-ps-package.sh moves the fork's own files into upstream's single ps package.
#
# Upstream f24b263c kept one package per area, stdlib/ps/core and
# stdlib/ps/crypto, and the fork's phpx_*.go files sat beside them. Upstream
# a2af1f5d collapsed the areas into one stdlib/ps package: the area files moved
# to stdlib/ps/<name>.go and the directories went away.
#
# follow.sh keeps a path named for the fork, so every stdlib/ps/<area>/phpx_*.go
# survived in a directory that no longer builds as the area. This step moves
# each one into stdlib/ps, renames the three identical test helpers so one
# package holds one copy, and rewrites the package clause the directory named.
#
# A test file in the external package cannot reach mustNew, so the one that
# needs a runtime through it takes testutil.Runtime instead.
#
# The step is idempotent: with no old directory left it does nothing.
set -u -o pipefail

root="$(git rev-parse --show-toplevel)" || exit 1
cd "${root}" || exit 1

moved=0
for area in compat core crypto files pexec; do
	dir="stdlib/ps/${area}"
	[ -d "${dir}" ] || continue
	for src in "${dir}"/phpx_*; do
		[ -e "${src}" ] || continue
		case "${src}" in
		*/phpx_testutil_test.go)
			# One mustNew serves the whole package. Keep the first copy.
			if [ -e stdlib/ps/phpx_testutil_test.go ]; then
				git rm -q --cached "${src}" 2>/dev/null || true
				rm -f "${src}"
				continue
			fi
			dest="stdlib/ps/phpx_testutil_test.go"
			;;
		*) dest="stdlib/ps/$(basename "${src}")" ;;
		esac
		mkdir -p "$(dirname "${dest}")" || exit 1
		git mv -f "${src}" "${dest}" 2>/dev/null || mv "${src}" "${dest}" || exit 1
		# The area named the package before the move; the single package is ps.
		# A test file that named the area's external package keeps its external
		# half, because an external test may not reach the package's own names.
		if grep -qE "^package ${area}_test$" "${dest}"; then
			sed -i -E 's/^package .*/package ps_test/' "${dest}"
		else
			sed -i -E 's/^package .*/package ps/' "${dest}"
		fi
		moved=$((moved + 1))
	done
	# An external test file reaches mustNew through the package under test,
	# which an external package cannot see. testutil.Runtime is the same helper.
	case "${area}" in
	pexec)
		if [ -f stdlib/ps/phpx_proc_test.go ]; then
			sed -i -E 's/^package ps$/package ps_test/' stdlib/ps/phpx_proc_test.go
			sed -i -E 's/mustNew\(/testutil.Runtime(/g' stdlib/ps/phpx_proc_test.go
			if ! grep -q 'internal/testutil' stdlib/ps/phpx_proc_test.go; then
				perl -0pi -e 's|(\n\t"github.com/titpetric/phpx/parser")|\n\t"github.com/titpetric/phpx/internal/testutil"$1|' stdlib/ps/phpx_proc_test.go
			fi
		fi
		;;
	esac
	rmdir "${dir}" 2>/dev/null || true
done

# The xxh3 tree is a package of its own under the fork's name; keep it a
# subpackage of the new home and point its importer there.
if [ -d stdlib/ps/crypto/phpx_xxh3 ]; then
	mkdir -p stdlib/ps || exit 1
	git mv -f stdlib/ps/crypto/phpx_xxh3 stdlib/ps/phpx_xxh3 2>/dev/null ||
		mv stdlib/ps/crypto/phpx_xxh3 stdlib/ps/phpx_xxh3 || exit 1
	rmdir stdlib/ps/crypto 2>/dev/null || true
	if [ -f stdlib/ps/phpx_xxh.go ]; then
		sed -i -E 's|github.com/titpetric/phpx/stdlib/ps/crypto/phpx_xxh3|github.com/titpetric/phpx/stdlib/ps/phpx_xxh3|' stdlib/ps/phpx_xxh.go
	fi
fi

# The fork's px area read the old subpackages by name.
if [ -f stdlib/px/phpx/tmpfile.go ]; then
	sed -i -E 's|"github.com/titpetric/phpx/stdlib/ps/files"|"github.com/titpetric/phpx/stdlib/ps"|; s/\bfiles\./ps./g' stdlib/px/phpx/tmpfile.go
fi
if [ -f stdlib/px/phpx/version.go ]; then
	sed -i -E 's|_ "github.com/titpetric/phpx/stdlib/ps/core"|_ "github.com/titpetric/phpx/stdlib/ps"|' stdlib/px/phpx/version.go
fi

echo "006: ${moved} fork files moved into stdlib/ps"
