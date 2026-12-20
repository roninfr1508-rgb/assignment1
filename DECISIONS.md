# Design Decisions

1. **Pointer vs Value Receivers:**
   - Used value receivers (`(r Rectangle)`, `(f FullTimeEmployee)`) for read-only methods (`Area`, `Perimeter`, `GetDetails`).
   - Used pointer receivers (`(l *Library)`, `(c *Company)`, `(a *BankAccount)`) for methods that modify internal state (`Add`, `Borrow`, `Return`, `Deposit`, `Withdraw`).

2. **Interfaces and Polymorphism:**
   - `Shape` and `Employee` interfaces are implemented implicitly in Go without an explicit `implements` keyword.
   - `[]Shape` holds different geometric figures and processes them uniformly in a loop.
   - `map[uint64]Employee` stores both `FullTimeEmployee` and `PartTimeEmployee` values, allowing `ListEmployees()` to call `GetDetails()` polymorphically.

3. **Data Storage and Initialization:**
   - Used `map` in `library` and `company` for fast O(1) lookups by ID.
   - Initialized maps with `make(...)` inside constructors (`NewLibrary`, `NewCompany`) to avoid `nil` map panics.

4. **Error Handling:**
   - Returned standard `error` values (`errors.New` / `fmt.Errorf`) for invalid inputs, duplicate IDs, and insufficient funds.
   - Checked `strconv.ParseFloat` errors in `bank` CLI input to prevent crashes on non-numeric input.