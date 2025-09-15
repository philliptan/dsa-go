# if with early returns (guard clauses) → fewer nested blocks

- for is the only loop. Three forms:
  - `for init; cond; post {}` (index loop)
  - `for cond {}` (while-like)
  - `for range xs {}` (iteration over slices/maps/strings)

- `switch` (no implicit fallthrough) → cleaner branching than chained `if`.

- Loop control:
  - `break`
  - `continue`
  - `labeled break` for escaping nested loops.

- Common DSA gotchas:
  - Off-by-one boundaries (`low, high, mid`).
  - `range` copies the element: don’t take `&v` of the loop variable.
  - Prefer guard clauses for invalid inputs.

- Use cases:
  - Binary search families (lower/upper bound, first/last true).
  - Two-pointer loops (sorted array pair sums, reverse in-place).
  - Sliding window with for + guard clauses (subarray problems).
  - Matrix/graph traversal with labeled breaks or early returns.
  - Partitioning (Dutch national flag) using for + switch.

- Real-world applied:
  - Log scanning: early return once a threshold pattern is found.
  - Metrics/time-series: binary search on timestamps (find first ≥ T).
  - Routing tables: two-pointer merge of sorted prefixes.
  - Image processing: break early when a defect pixel is detected.
  - Compiler/tokenizers: switch on character classes for speed/clarity.
