# Capstan starter

The starter project for [Capstan](https://capstan-operator.github.io/), a Kubernetes operator framework for people and coding agents. It ships no example operator. `make:resource` is the start.

## Quick start

```bash
capstan new my-operator
cd my-operator
capstan test

capstan make:resource Greeting --group=hello.example.com --short=greet --version=v1alpha1 --field=greet
capstan test
capstan build --out=deploy
capstan run
```

To run against a local cluster with rebuilds on save:

```bash
kind create cluster --name my-operator --config kind.yaml --kubeconfig bin/kubeconfig
KUBECONFIG=bin/kubeconfig capstan dev
```

`make:resource` writes the API type, a reconciler, a factory and two tests. The reconciler copies `spec.greet` into `status.message`. Change `Reconcile` in `controllers/greeting`, run the tests, then try it on a cluster.

## Develop

Install [mise](https://mise.jdx.dev/), then run:

```sh
mise install
```

This installs Go, golangci-lint and pre-commit, and sets up the git hooks. Commits run the format, vet, tidy and lint checks. Pushes run the tests.

## Commands

| Command | What it does |
|---|---|
| `run` | Runs the operator. This is the entry point in the image. |
| `install` | Applies the CRDs to the current cluster. Flag: `--print`. |
| `build` | Writes the CRDs, RBAC and webhook configurations to `deploy/`. Prints each file it created, updated or removed. Flags: `--out`, `--check`, `--service`, `--namespace`, `--watch-namespace`, `--image`. |
| `test` | Runs the tests with a readable summary. Flags: `--filter`, `--parallel`, `--coverage`. Arguments after `--` go to `go test`. |
| `fmt` | Runs `go fix`, `golangci-lint` and `gofmt`. Flag: `--check`. |
| `make:resource NAME` | Writes a resource, its reconciler, a factory and tests. Flags: `--group`, `--version`, `--short`, `--field`. |
| `about` | Prints the name, the group and the controllers. |

## Layout

```
bootstrap/    Options(): the whole operator as data, with its resources and conversions
controllers/  All(c, cfg) and one folder per resource
services/     Services, New(env, app), From(ctx)
commands/     your own console commands and Schedule
tests/        tests.New(t) and the feature tests
```

Add a controller to `controllers.All` and a command to `commands.All`. `make:resource` adds the controller line for you.
