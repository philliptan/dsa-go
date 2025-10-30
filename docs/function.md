## Function && errors

- Pure functions (no side effects) are easiest to test and reuse in DSA.
- Prefer multiple return values over exceptions: v, err.
- Guard clauses check preconditions early; return typed errors (e.g., ErrEmpty).
- Comparators & predicates are tiny function values you pass around to generalize logic.
- Panics are for truly impossible states; in DSA utilities, prefer errors.
