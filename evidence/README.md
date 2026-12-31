# Transfers behind the notes in the list

One file for each vault whose entry has `sent_on`. One row is one transfer, with the transaction that made it, so
anyone can open it on an explorer and add the rows up.

- They were read on 31 December 2026 from each account's whole history, using Stellar's Horizon server.
- They hold the large transfers between a linked wallet and the places its entry names. Money moved into the vault
  itself or into lending pools is left out.
- `ethereum_address` is filled in where Circle's bridge was told to pay an address on Ethereum (its network 0).
