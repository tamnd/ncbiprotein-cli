---
title: "Resource URIs"
description: "Use ncbiprotein as a database/sql-style driver so a host program can address ncbiprotein as ncbiprotein:// URIs."
weight: 20
---

`ncbiprotein` is a command line, but the `ncbiprotein` Go package is also a
small driver that makes ncbiprotein addressable as a resource URI. A host
program registers it the way a program registers a database driver with
`database/sql`, then dereferences `ncbiprotein://` URIs without knowing
anything about how ncbiprotein is fetched.

The host that does this today is [ant](https://github.com/tamnd/ant), a single
binary that puts one URI namespace over a family of site tools. The examples
below use `ant`; any program that links the package gets the same behaviour.

## Mounting the driver

A host enables the driver with one blank import, exactly like `import _
"github.com/lib/pq"`:

```go
import _ "github.com/tamnd/ncbiprotein-cli/ncbiprotein"
```

The package's `init` registers a domain with the scheme `ncbiprotein` for the
host `ncbiprotein.com`. The standalone `ncbiprotein` binary does not change.

## Addressing records

A URI is `scheme://authority/id`. The scaffold ships one type:

| URI                              | What it is                              |
| -------------------------------- | --------------------------------------- |
| `ncbiprotein://page/<path>`    | a page, keyed by its path on ncbiprotein.com |

```bash
ant get ncbiprotein://page/<path>    # the page record
ant cat ncbiprotein://page/<path>    # just the body text
ant url ncbiprotein://page/<path>    # the live https URL
ant resolve https://ncbiprotein.com/<path> # a pasted link, back to its URI
```

As you add resolver operations in `ncbiprotein/domain.go`, each new `URIType`
becomes another addressable authority here, with no extra wiring. See
[add a command](/guides/adding-a-command/).

## Walking the graph

`ls` lists the members of a collection, and every member is itself an
addressable URI, so a host can follow the graph and write it to disk:

```bash
ant ls     ncbiprotein://page/<path>             # the pages this one links to
ant export ncbiprotein://page/<path> --follow 1 --to ./data
```

The example `links` op emits page stubs, so each listed member is a
`ncbiprotein://page/` URI in its own right. When you model edges between your
real records with `kit:"link"` tags, `ant export --follow` and `ant graph` walk
those edges too, across tools when a link points at another site's scheme.

## Why this is the same code

The driver and the binary share one definition per operation. A resolver op
answers both `ncbiprotein page` on the command line and `ant get
ncbiprotein://page/...` through a host, from the same handler and the same
client. There is no second implementation to keep in step.
