# Assignment 1 — Go Fundamentals

A console application implementing four packages (`library`, `shapes`, `company`, `bank`) integrated through a central menu in `main.go`.

## Project Structure
- `main.go` — entry point with a CLI menu routing to each package
- `library/` — book management (`Add`, `Borrow`, `Return`, `List`) using a `map`
- `shapes/` — `Shape` interface with `Rectangle`, `Circle`, `Square`, and `Triangle`
- `company/` — `Employee` interface with `FullTimeEmployee` and `PartTimeEmployee` stored in a `map`
- `bank/` — `BankAccount` with `Deposit`, `Withdraw`, balance check, and transaction history

## How to Run
```bash
go run .