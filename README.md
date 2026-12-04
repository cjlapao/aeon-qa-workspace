# hello

`hello` prints a greeting, in English or Portuguese.

## What it does

The program builds a greeting from an optional name and an optional language:

| You run | It prints |
| --- | --- |
| `hello` | `Hello, world!` |
| `hello Alice` | `Hello, Alice!` |
| `hello Alice pt` | `Olá, Alice!` |
| `hello "" pt` | `Olá, mundo!` |
| `hello Alice fr` | `Hello, Alice!` |

English is the default language, so `hello Alice` needs no language argument.
`pt` selects Portuguese, and an unsupported language such as `fr` falls back to
English. A name that is the empty string gets that language's own greeting with
no name in it: `Hello, world!` in English, `Olá, mundo!` in Portuguese.

The name is the first argument and the language the second, optional one.
Language matching is exact and case-sensitive: the supported codes are `en`
(English) and `pt` (Portuguese), and anything else — including `EN`, `pt-PT`
and an empty string — is answered in English. The name is used exactly as
typed; it is never trimmed or case-folded, so a name of two spaces is a name,
not an empty one.

More than two arguments is a usage error: the usage line goes to standard
error and the exit code is `1`. A greeting that cannot be written (a closed
pipe, for example) is also reported on standard error with exit code `1` — the
command never exits `0` on a line the reader did not receive.

## How to build and run

From the repository root (Go 1.22 or newer, standard library only):

```sh
go run ./cmd/hello                 # Hello, world!
go run ./cmd/hello Alice           # Hello, Alice!
go run ./cmd/hello Alice pt        # Olá, Alice!
```

To build a binary instead — note the path is outside the repository, so the
build does not leave an artifact in the working tree:

```sh
go build -o /tmp/hello ./cmd/hello
/tmp/hello Alice pt
```

## Layout

- `cmd/hello` — the command. `main` is a thin OS edge over
  `run(args, stdout, stderr) int`, which parses the arguments and prints
  the greeting.
- `internal/greet` — `Greet(name)` for English and `GreetIn(name, lang)`
  for the supported languages.

## Tests

```sh
go vet ./...
go test ./... -race -cover
```

The command's tests drive `run` and `parseArgs` with injected writers, so they
never start the compiled binary.
