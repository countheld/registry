# How the registry works

For people changing the list or using it in code. What an entry means is in the [README](README.md).

## The parts

```text
vaults/<id>.json     one entry for each vault
registry.go          reads every entry and refuses a bad one
address.go           checks a contract address, checksum included
registry_test.go     runs those checks on every change
```

The entries are built into the Go package, so a program needs no files and no server:

```go
vaults, err := registry.All()
```

`All` gives every entry or an error that lists all the problems, never part of the list.

## Who reads it

```text
registry  -->  checker  (which vaults, which reader, which tokens to look for)
registry  -->  site     (the names, the words about the total, and the links)
```

Both use one fixed version of this repository. A change made here reaches the live page when the checker and the site
move to the newer version.

## What is checked

- The file is named after the entry's `id`, and has no field that is not known.
- The contract and the wallet tokens are real contract addresses, and no vault or token is there twice.
- `reader` is a kind the checker knows, and `code` has the form of a code hash.
- There is at least one link, and every link is `https`.
- No words accuse anybody.

Whether the words are true cannot be tested. That is what the links are for.
