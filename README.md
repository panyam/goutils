# panyam/goutils

The package panyam/goutils implements a few common utility methods for a variety of use cases.

---

* [Install](#install)
* [Contributing](#contributing)

---

## Install

With a [correctly configured](https://golang.org/doc/install#testing) Go toolchain:

```sh
go get -u github.com/panyam/goutils
```

## Contributing

`make ci` runs all of CI through `scripts/ci.sh`. The GitHub workflow sets up Go and runs
`make ci-test`, the same group ([local-ci](https://github.com/panyam/ci-actions/blob/main/local-ci/MIGRATING.md)).
Run `make hooks` once per clone to install the pre-push hook.
