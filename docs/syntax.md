- **Packages & imports**:
  - Every file starts with `package`.
  - Reuse via `import`.

- **Declarations**:
  - `var` (zero-values).
  - `const`.
  - Short `:=`.

- **Types you’ll use a lot**:
  - `int`
  - `bool`
  - `string`
  - `[]T` (slice)
  - `[N]T` (array)
  - `map[K]V`
  - `struct{}`

- **Loops**:
  - Only `for`.
  - Use `for … range` to iterate slices/maps/strings.

- **Visibility**:
  - Identifiers starting with Uppercase are exported.

- **Error handling**:
  - Return error values (no exceptions).

- **Zero values**:
  - Numbers → `0`.
  - Bool → `false`.
  - String → `""`.
  - Pointers/slices/maps → `nil`.

## Idiomatic naming

- **General rules**:
  - MixedCaps, no underscores for identifiers: `maxValue`, `BinarySearch`, `userID`.
  - Export rule: Uppercase first letter → exported (e.g., `Stack.Push`). Lowercase → internal (e.g., `push`, `top`).
  - Package names: all lowercase, short, no underscores/plurals, avoid stutter (e.g., `stack`, not `data_structures` or `stacks`).

- **Naming conventions**:
  - Avoid “Get”: use `Value()` not `GetValue()`. Use `SetValue()` if you truly need a setter.
  - Acronyms/initialisms: keep them intact (e.g., `URL`, `HTTP`, `ID`, `JSON`).
    - Exported: `ParseURL`, `HTTPRequest`.
    - Unexported: `url`, `httpServer`, `userID` (note `ID` stays caps in the middle).
  - Receivers: short, usually one letter from the type (e.g., `s *Stack`, `g *Graph`, `t *Tree`).

- **Errors**:
  - Sentinel errors as `var ErrNotFound = ...`.
  - Function results: `v, err`. Wrap with `%w`.

- **Interfaces**:
  - Single-method often end with `-er` (e.g., `Reader`, `Hasher`, `Walker`).
  - Multi-method: noun phrase (e.g., `Heap`, `Sorter`).

- **Common short names**:
  - `ctx` → `context.Context`.
  - `t` → `time.Time`.
  - `d` → `time.Duration`.
  - `n/i/j` → Indices.
  - `xs` → Slices.

- **Generics**:
  - `T` → Element.
  - `K/V` → Map-like.
  - `N` → Numeric type sets ~`int|~int64`.
