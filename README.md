# hr-merchant-hlf

Solution repository for the **Merchant Registry** Hyperledger Fabric chaincode
challenge (NPCI / HackerRank, Basic).

Standard Fabric **test-network** plus a chaincode skeleton at
[`chaincode/merchant.go`](chaincode/merchant.go). Cloned into the candidate's
environment by the HackerRank Setup Script (via [`setup.sh`](setup.sh)).

## Candidate task
1. Implement the functions in `chaincode/merchant.go`.
2. Deploy: `cd test-network && ./network.sh deployCC -ccn merchantcc -ccp ../chaincode -ccl go`
3. Register m1 (FreshMart, Grocery), then update its status to INACTIVE.

---

Authored by **Dayal Mukati** — [dayalmukati.com](https://dayalmukati.com)
