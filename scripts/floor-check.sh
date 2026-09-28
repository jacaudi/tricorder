#!/bin/sh
# Assert config/golangci.yml is a superset of the fleet lint floor (design §8.1).
# FLOOR and CONFIG override the default paths (used by the negative test).
set -eu

FLOOR="${FLOOR:-config/fleet-floor.golangci.yml}"
CONFIG="${CONFIG:-config/golangci.yml}"
export FLOOR CONFIG
fail=0

command -v yq >/dev/null || { echo "yq (v4) not installed: brew install yq" >&2; exit 1; }

check() { # $1 = item label, $2 = yq expression that prints "true" when the item holds
	result=$(yq -n "$2")
	if [ "${result}" != "true" ]; then
		echo "FAIL ${1}"
		fail=1
	else
		echo "ok   ${1}"
	fi
}

# Item 1 also rejects a floor linter listed in linters.disable: golangci-lint
# accepts a linter in both lists and disables it.
check "1 every floor linter enabled" \
	'(((load(env(FLOOR)).linters.enable) - (load(env(CONFIG)).linters.enable)) | length == 0) and (((load(env(CONFIG)).linters.disable // []) - ((load(env(CONFIG)).linters.disable // []) - load(env(FLOOR)).linters.enable)) | length == 0)'
check "2 every floor revive rule present" \
	'([load(env(FLOOR)).linters.settings.revive.rules[].name] - [load(env(CONFIG)).linters.settings.revive.rules[].name]) | length == 0'
check "3 every floor formatter enabled" \
	'((load(env(FLOOR)).formatters.enable) - (load(env(CONFIG)).formatters.enable)) | length == 0'
check "4 gocyclo min-complexity no looser than the floor" \
	'load(env(CONFIG)).linters.settings.gocyclo.["min-complexity"] <= load(env(FLOOR)).linters.settings.gocyclo.["min-complexity"]'
check "5 errorlint and nolintlint checks on" \
	'(load(env(CONFIG)).linters.settings.errorlint.asserts == true) and (load(env(CONFIG)).linters.settings.errorlint.comparison == true) and (load(env(CONFIG)).linters.settings.errorlint.errorf == true) and (load(env(CONFIG)).linters.settings.nolintlint.["require-explanation"] == true) and (load(env(CONFIG)).linters.settings.nolintlint.["require-specific"] == true)'
check "6 gosec excludes within the floor's" \
	'((load(env(CONFIG)).linters.settings.gosec.excludes // []) - (load(env(FLOOR)).linters.settings.gosec.excludes)) | length == 0'
check "7 issue caps off" \
	'(load(env(CONFIG)).issues.["max-issues-per-linter"] == 0) and (load(env(CONFIG)).issues.["max-same-issues"] == 0)'
check "8 examples\$ linted and formatted; other floor paths kept" \
	'(((load(env(FLOOR)).linters.exclusions.paths - ["examples$"]) - load(env(CONFIG)).linters.exclusions.paths) | length == 0) and (((load(env(FLOOR)).formatters.exclusions.paths - ["examples$"]) - load(env(CONFIG)).formatters.exclusions.paths) | length == 0) and ((load(env(CONFIG)).linters.exclusions.paths | contains(["examples$"])) | not) and ((load(env(CONFIG)).formatters.exclusions.paths | contains(["examples$"])) | not)'
check "9 run.tests on; generated exclusions lax" \
	'(load(env(CONFIG)).run.tests == true) and (load(env(CONFIG)).linters.exclusions.generated == "lax") and (load(env(CONFIG)).formatters.exclusions.generated == "lax")'
check "10 every added exclusion rule and path carries a deviation: head comment" \
	'([(load(env(CONFIG)).linters.exclusions.rules - load(env(FLOOR)).linters.exclusions.rules)[] | head_comment | test("(?m)^deviation:")] | all) and ([(load(env(CONFIG)).linters.exclusions.paths - load(env(FLOOR)).linters.exclusions.paths)[] | head_comment | test("(?m)^deviation:")] | all) and ([(load(env(CONFIG)).formatters.exclusions.paths - load(env(FLOOR)).formatters.exclusions.paths)[] | head_comment | test("(?m)^deviation:")] | all)'

[ "${fail}" = "0" ] || { echo "config/golangci.yml is not a superset of the fleet floor" >&2; exit 1; }
