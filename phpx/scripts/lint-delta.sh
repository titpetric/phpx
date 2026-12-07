#!/usr/bin/env bash
#
# lint-delta.sh gates splint on a baseline rather than on zero.
#
# Upstream's `atkins lint` runs `splint ./...` bare over a tree that sits at
# zero. The fork does not: its documents and its fork-owned files keep prose
# splint reports at every severity, and the overlaid files carry upstream's old
# comments. A gate at zero would be red before the first commit and would say
# nothing about the change in front of it.
#
# So the gate is a ratchet, the one scripts/vale-gate.sh uses. The baseline is
# phpx/splint-baseline.txt, one rule and a count per line, and a run fails when
# a rule counts more than the baseline. A rule that shrinks passes and the same
# commit lowers its number, or removes the line when it reaches zero. `--update`
# rewrites the file from the tree and is the only way to raise one.
#
# The upstream column stays in the table as the measure the rule was written
# for: a rule the fork adds is a finding upstream does not have, and seeing the
# two numbers beside each other is how a backlog is read. It does not decide
# the run.
set -u -o pipefail

branch="${PHPX_UPSTREAM_BRANCH:-main}"
base_ref="upstream/${branch}"
baseline="phpx/splint-baseline.txt"

root="$(git rev-parse --show-toplevel)" || exit 1
cd "${root}" || exit 1

# One line per rule, "name count". splint writes a workflow command per finding
# and title= carries the rule that reported it.
rules() {
	grep -o 'title=[a-z/-]*' | sed 's/^title=//' | sort | uniq -c | awk '{print $2, $1}' | sort
}

head_counts="$(mktemp)"
base_counts="$(mktemp)"
work="$(mktemp -d)"
trap 'git worktree remove --force "${work}/base" >/dev/null 2>&1; rm -rf "${work}" "${head_counts}" "${base_counts}"' EXIT

splint ./... 2>&1 | rules >"${head_counts}"

if [ "${1:-}" = "--update" ]; then
	cp "${head_counts}" "${baseline}" || exit 1
	echo "lint-delta: baseline written, $(wc -l <"${baseline}" | tr -d ' ') rules"
	exit 0
fi

if [ ! -f "${baseline}" ]; then
	echo "lint-delta: ${baseline} is missing; run with --update in the commit that adds it" >&2
	exit 1
fi

upstream=0
if git rev-parse --verify --quiet "${base_ref}" >/dev/null; then
	if git worktree add --detach "${work}/base" "${base_ref}" >/dev/null 2>&1; then
		(cd "${work}/base" && splint ./... 2>&1) | rules >"${base_counts}"
		upstream=1
	fi
fi

status=0
printf '%-26s %9s %6s %8s\n' RULE BASELINE HEAD UPSTREAM
while read -r rule count; do
	allowed="$(awk -v r="${rule}" '$1 == r {print $2}' "${baseline}")"
	allowed="${allowed:-0}"
	up="$(awk -v r="${rule}" '$1 == r {print $2}' "${base_counts}")"
	up="${up:-0}"
	if [ "${upstream}" -eq 0 ]; then
		up="-"
	fi
	printf '%-26s %9s %6s %8s' "${rule}" "${allowed}" "${count}" "${up}"
	if [ "${count}" -gt "${allowed}" ]; then
		printf '  grew by %s\n' "$((count - allowed))"
		status=1
	else
		printf '\n'
	fi
done <"${head_counts}"

if [ "${status}" -ne 0 ]; then
	echo "lint-delta: a rule grew over ${baseline}; lower the finding, or update the baseline in the commit that adds the debt" >&2
	exit 1
fi

echo "lint-delta: no rule grew over ${baseline}"
