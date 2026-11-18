// reel-life's project layer: what this one project declares above the
// floor. The floor is the owning valley's policy/instance (policy/valley);
// this layer binds reel-life alone, and a project can only add to its own
// layer.
package verification

project: {
	// Every check below is the flake check of the same name in
	// nix/checks.nix, built for the runner's own system.
	let ownChecks = [
		"build",
		"go-test",
		"go-vet",
		"eval",
		"outcome-report",
	]
	for n in ownChecks {
		checks: (n): {
			runner:    "nix"
			attribute: n
		}
	}

	// outcome-report boots a NixOS machine running the module and reads the
	// outcome summary as an operator would. Every other check takes seconds
	// once the vendored modules are built.
	checks: "outcome-report": cost: "slow"

	// A path in two classes requires both sets.

	// The Go source, its test data, its module files, and the Makefile the
	// Go checks run.
	classes: go: {
		paths: "cmd/**":      true
		paths: "internal/**": true
		paths: "go.mod":      true
		paths: "go.sum":      true
		paths: "Makefile":    true
		requires: build:      true
		requires: "go-test":  true
		requires: "go-vet":   true
		requires: eval:       true
	}

	// The outcome summary binary, the packages it builds with, and the
	// module files it builds under, which outcome-report runs inside the
	// machine.
	classes: "outcome-report": {
		paths: "cmd/reel-life-report/**": true
		paths: "internal/evaluation/**":  true
		paths: "internal/events/**":      true
		paths: "go.mod":                  true
		paths: "go.sum":                  true
		requires: "outcome-report":       true
	}

	// The flake and nix/ define every check and the package each builds,
	// and this policy decides which checks a change requires, so a change to
	// any of them requires every check. An approval of such a change carries
	// across no landing.
	classes: build: {
		paths: "flake.nix":  true
		paths: "flake.lock": true
		paths: "nix/**":     true
		paths: "policy/**":  true
		requires: {for n in ownChecks {(n): true}}
		carry: exact: true
	}
}

// What no class above covers falls to the floor's `unclassified` rule and
// requires prose-format alone: the Dockerfile, the example configuration,
// assets/, and editor, agent and CI settings, files no check reads.
