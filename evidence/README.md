# Transfers behind the notes in the list

One file for each vault whose entry has `sent_on`. Each row is one movement, with the transaction that made it, so
anyone can open it on an explorer and add the rows up. `what` says which kind:

- `payment`: money or a token moved from one account to another.
- `made`: a new token was created for the wallet. `from` is the account that signed for it.
- `sent`: the wallet moved a token that is a contract of its own.

They were read on 31 December 2026 from the accounts' whole histories, using Stellar's Horizon server. They hold the
large movements between a linked wallet and the places its entry names, both ways. Money moved into the vault itself
or into lending pools is left out. `ethereum_address` is filled in where Circle's bridge was told to pay an address on
Ethereum (its network 0).
