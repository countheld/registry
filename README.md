<p align="center"><img src="https://raw.githubusercontent.com/countheld/.github/main/profile/logo.svg" alt="Countheld logo: a one-eyed tape measure" width="120"></p>

# Countheld registry: where each Stellar vault's total comes from

[![Built for Stellar](https://img.shields.io/badge/built%20for-Stellar-000000?logo=stellar&logoColor=white)](https://stellar.org)
[![Soroban](https://img.shields.io/badge/reads-Soroban%20vaults-7B61FF)](https://developers.stellar.org/docs/build/smart-contracts/overview)
[![CI](https://github.com/countheld/registry/actions/workflows/ci.yml/badge.svg)](https://github.com/countheld/registry/actions/workflows/ci.yml)
![Network](https://img.shields.io/badge/network-Stellar%20mainnet%2C%20read%20only-blue)
![Status](https://img.shields.io/badge/status-early%2C%20not%20audited-orange)
[![Licence](https://img.shields.io/badge/licence-MIT-lightgrey)](LICENSE)

**Built for Stellar.** **[See the live page](https://countheld.github.io/site/)** · **Documentation:** [Why this exists](#why-this-exists) · [What gets listed](#what-gets-listed) · [An entry](#an-entry) · [Check the list](#check-the-list) · [Correct something](#something-wrong) · [Limits](#what-it-cannot-tell-you) · [How it works](ARCHITECTURE.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md) · [Security](SECURITY.md)

A public list of Stellar vaults, and where each vault's total comes from.

## Why this exists

People put money in a vault and a manager invests it. The vault then shows a total. Sometimes the contract works that
total out itself. Sometimes a person sets part or all of it. From the outside, both look the same.

A program can read a balance, but it cannot tell from a total alone how that total was made. Someone has to read the
code and the public records, write down what they show and link to it, so that others can open the links and disagree.
That is this list. It says for each vault:

- which contract to read, and how;
- where its total comes from, in plain words, with links;
- which version of the code those words were written about;
- which other tokens to look for in its wallets.

Keeping this apart from the program that does the reading means anyone can correct a statement, or add a vault of a
kind the checker already reads, with a change to one entry.

## The three parts

| Repository | What it does |
|---|---|
| **registry** (this one) | says which vaults to read, and where each one's total comes from |
| [checker](https://github.com/countheld/checker) | reads each vault on Stellar and works out what can be seen |
| [site](https://github.com/countheld/site) | publishes the results once a day as a [web page](https://countheld.github.io/site/) |

## Who it is for

- **People about to put money in a Stellar vault**, who want to know if the money can be seen.
- **Wallets and apps that offer vaults to their users**, who have to check them first.
- **Sites and researchers that publish vault totals.**

## What gets listed

Any product on Stellar mainnet that takes deposits from the public and reports a total. Good results are listed the
same way as bad ones. Being listed is not a warning, and it is not a recommendation.

## An entry

One file per vault, in [`vaults/`](vaults/):

```json
{
  "id": "example-vault",
  "name": "Example Vault",
  "manager": "Example Labs",
  "contract": "C...",
  "reader": "upshift",
  "code": "64 letters and numbers",
  "total": "One or two plain sentences on where the reported total comes from.",
  "evidence": [
    { "shows": "What the link shows", "link": "https://..." }
  ]
}
```

`code` is the hash of the code the contract ran when the entry was written. A contract can be given new code, and the
words in `total` may then stop being true. When the two differ, the checker and the live page say so.

A manager's wallet can hold other tokens too. The network cannot list everything a wallet holds, so an entry may add
`wallet_tokens`: the contracts of tokens to look for. The checker reads the amounts itself.

Name every token those wallets hold, whether or not it flatters the manager. Two are left out: the vault's own shares,
which are not money behind it, and the XLM an account keeps to pay fees. An account's balances are on any block
explorer. A token that is a contract of its own is not there. It shows up in what the wallet has done, or only in the
history of whoever made it for the wallet, so look through the accounts the wallet pays too.

Where the wallets then sent money is often the next question. `sent_on` answers it as far as public records did on
one day: `read` is that day, and each of `lines` is one plain sentence with its link. The transfers behind the sums go
in [`evidence/`](evidence/). Nothing is counted from them: sending money somewhere does not show that it is there.

Wallet addresses are not kept here. The checker reads them from the vault's own contract, so nobody has to guess who
owns a wallet.

## Check the list

```sh
go test ./...
```

It refuses an entry with a wrong address, no evidence, a repeated contract, or words that accuse somebody.

## Something wrong?

Open an issue or a pull request with a link that shows the right answer. This is open to everyone, including the
companies listed.

## What it cannot tell you

- **It is not every vault.** A vault that is not listed has not been judged in any way.
- **An entry is about one version of the code.** The checker says when the vault's own code has changed. It does not
  say when a strategy the vault uses has changed.
- **A link to published code does not prove** that the contract on mainnet was built from it.
- **The test checks an entry's form, not its truth.** A link that is there is not proof that it shows what the entry
  says. Someone has to open it and read it.
- **Only listed tokens are looked for** in a manager's wallets, besides the vault's own.
- **A page on a block explorer can change** how it looks or what it shows. A link to a file names its commit.
- **It is not advice.** Being listed is not a warning, and it is not a recommendation.

## Licence

[MIT](LICENSE)
