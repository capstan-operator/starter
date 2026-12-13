# Capstan starter

The starter project for [Capstan](https://capstan-operator.github.io/), a Kubernetes operator framework for people and coding agents. It ships no example operator. `make:resource` is the start.

## Quick start

```bash
capstan new my-operator
cd my-operator
go test ./...

capstan make:resource Database --group=db.acme.io
go test ./...
capstan build --out=deploy
capstan run
```

To run against a local cluster with rebuilds on save:

```bash
kind create cluster --name my-operator --config kind.yaml --kubeconfig bin/kubeconfig
KUBECONFIG=bin/kubeconfig capstan dev
```

`make:resource` writes the API type, a reconciler, a factory and two tests. Fill in `Reconcile` in `controllers/database`, run the tests, then try it on a cluster.

## Commands

| Command | What it does |
|---|---|
| `run` | Runs the operator. This is the entry point in the image. |
| `install` | Applies the CRDs to the current cluster. Flag: `--print`. |
| `build` | Writes the CRDs, RBAC and webhook configurations to `deploy/`. Flags: `--out`, `--check`, `--service`, `--namespace`, `--watch-namespace`. |
| `make:resource NAME` | Writes a resource, its reconciler, a factory and tests. Flags: `--group`, `--short`. |
| `about` | Prints the name, the group and the controllers. |

## Layout

```
bootstrap/    Options(): the whole operator as data
controllers/  Controllers(c, cfg) and one folder per resource
services/     Services, New(env, app), From(ctx)
commands/     your own console commands and Schedule
tests/        tests.New(t) and the feature tests
```

Add a controller to `controllers.Controllers` and a command to `commands.All`. `make:resource` adds the controller line for you.
