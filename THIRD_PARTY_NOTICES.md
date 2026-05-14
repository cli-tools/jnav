# Third-Party Notices

`jnav` is MIT licensed. Release binaries bundle or link third-party software
whose upstream license notices must be preserved.

## jq / libjq

Release builds pin `jqlang/jq` at `jq-1.8.1`.

License: MIT

Source: https://github.com/jqlang/jq

## Oniguruma

Release builds link Oniguruma through jq for regular expression support.

License: BSD-style license.

Source: https://github.com/kkos/oniguruma

## decNumber

jq includes IBM decNumber code.

License: ICU License.

Source: https://speleotrove.com/decimal/

## Go Modules

Go module dependency licenses are listed by their upstream projects and can be
inspected from `go.sum` for the exact module versions used in a build.
