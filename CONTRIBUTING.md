# Contributing

Thanks for helping. Adding one vault is a good first change.

## What you need

- Go, at the version in [`go.mod`](go.mod) or newer

## Add a vault

1. Copy a file in `vaults/` and name it after the vault's `id`.
2. Say in one or two plain sentences where its reported total comes from.
3. Add a link for every claim you make.
4. Run `go test ./...`.

If the vault needs a new kind of `reader`, open an issue first. The checker has to support it.

## Sending a change

- Keep a pull request to one thing.
- Update [ROADMAP.md](ROADMAP.md) in the same pull request. If your change touches no item, put
  `Roadmap: none - <reason>` on a line of its own in a commit message. CI checks this.
- A bug fix comes with a test that fails without the fix.
- Say how you checked it, and say what you could not check.

## Things we're strict about

- **Facts only.** Write what the chain shows. If something cannot be seen, say "not shown". We do not accuse anyone.
- **No guesses.** If you cannot link to it, leave it out.
- **No personal data**, and no names of private people.

## Security problems

See [SECURITY.md](SECURITY.md).
