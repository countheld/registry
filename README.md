# Countheld registry: where each Stellar vault's total comes from

[![Built for Stellar](https://img.shields.io/badge/built%20for-Stellar-000000?logo=stellar&logoColor=white)](https://stellar.org)
[![Soroban](https://img.shields.io/badge/reads-Soroban%20vaults-7B61FF)](https://developers.stellar.org/docs/build/smart-contracts/overview)
[![CI](https://github.com/countheld/registry/actions/workflows/ci.yml/badge.svg)](https://github.com/countheld/registry/actions/workflows/ci.yml)
![Network](https://img.shields.io/badge/network-Stellar%20mainnet%2C%20read%20only-blue)
![Status](https://img.shields.io/badge/status-early%2C%20not%20audited-orange)
[![Licence](https://img.shields.io/badge/licence-MIT-lightgrey)](LICENSE)

**Built for Stellar.** **[See the live page](https://countheld.github.io/site/)** · **Documentation:** [What gets listed](#what-gets-listed) · [An entry](#an-entry) · [Check the list](#check-the-list) · [Correct something](#something-wrong) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md) · [Security](SECURITY.md)

A public list of Stellar vaults, and where each vault's total comes from.

People put money in a vault and a manager invests it. The vault then shows a total. Sometimes the contract works that
total out itself. Sometimes a person sets part of it. From the outside, both look the same.

This list says which is which, with a link for every claim. The checker reads this list to compare what a vault
reports with what the chain shows.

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

## Licence

[MIT](LICENSE)
