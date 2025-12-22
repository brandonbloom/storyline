## 0. What this is

A **streamed, line-oriented event protocol** for terminal output that supports:

* append-only scrollback
* replaceable / live state
* incremental structured views (tables, trees)
* sensible behavior when `head`/`tail`ed
* multiple publishers multiplexed together
* multiple renderer classes (TTY, history UI, etc.)

It is explicitly a **cache + event stream**, not an authoritative database.

---

## 1. Transport & framing

* **Line-oriented, plain text**
* One event per line
* Easy to emit from any language
* Easy to inspect, tail, grep

### General line shape

```
<op> <k=v tokens...> [ | <raw tail text> ]
```

* Tokens before `|` are parsed
* `|` means “rest of line is literal string”
* Values may be:

  * bare tokens → string
  * JSON literals: `"..."`, `{...}`, `[...]`, `true|false|null`
* No binary framing, no length counting

---

## 2. Common fields (all ops)

* `source` – publisher id (string)
* `seq` – monotonically increasing per source
* `(source, seq)` gives stable ordering + multiplex safety

---

## 3. Append-only stream (scrollback)

### `append`

Immutable, ordered output.

```
append source=worker-1 seq=17 level=info |Downloading artifacts…
```

Semantics:

* Always append
* Never rewritten
* Always visible in non-interactive output
* Primary thing you want when piping to logs

---

## 4. Keyed replaceable state (live cache)

### `put`

Create or replace a value at a key path.

```
put source=worker-1 seq=18 path=build.progress layout=flow wrap=word |[====>    ] 42/120
```

* `(source, path)` is the identity
* Replaces previous value at that key
* Renderer shows current values of all live keys as the “tail”
* Ordering = **first time a key is seen**

### `del`

Remove a key.

```
del source=worker-1 seq=25 path=build.progress
```

---

## 5. Layout model for `put` text

### Text rules

* `\n` = hard line breaks
* spaces preserved literally
* `\t` expands to tab stops (width 8)

### Layout knobs (v1)

* `layout=flow | prelaid`

  * `flow`: renderer reflows on resize
  * `prelaid`: renderer does not reflow
* `wrap=word | char | off`
* `overflow_x=ellipsis | clip` (default: `ellipsis`)

Vertical constraints intentionally **not** in v1 (scrollback-friendly).

---

## 6. Tables (first-class, incremental)

A table is a keyed collection at `path`.

### Row upsert

```
tput source=… seq=… path=rank.tests key=testA name="Login" ms="98"
```

* Replaces the entire row `(source, path, key)`
* Values are strings / JSON literals

### Row delete

```
tdel source=… seq=… path=rank.tests key=testA
```

### Table view metadata (best-effort)

```
tview source=… seq=… path=rank.tests \
  cols=["name","ms"] \
  sort=ms dir=desc \
  fmt.ms=duration \
  header|Slowest tests
```

Semantics:

* `tview` is **presentation metadata**
* Rows are authoritative; view may be missing if stream is truncated
* Publishers should re-emit `tview` periodically for robustness
* Sorting is renderer-side; row updates can reorder table

### Formats

* `fmt.<col>=currency | date | duration | percent | …`
* Formatting implies sort semantics when possible
* Core data remains strings

---

## 7. Trees (first-class, incremental)

Tree = keyed nodes with parent pointers.

### Node upsert

```
nput source=… seq=… path=proc.tree key=pid123 parent=pid42 label="worker"
```

### Node delete

```
ndel source=… seq=… path=proc.tree key=pid123
```

Semantics:

* Renderer reconstructs tree from nodes
* Missing parents → node floats at root
* Ordering among siblings = insertion order (v1)

---

## 8. Multiplexing

* Multiple publishers freely interleave
* `(source, path)` namespaces all live state
* Renderers may group by source or flatten

---

## 9. Head / tail behavior (explicitly supported)

* `append` lines are always meaningful
* `put` / `tput` / `nput` are **idempotent upserts**
* If you miss earlier state:

  * you still see current rows/nodes/chunks
  * presentation metadata may degrade gracefully
* No required snapshots

---

## 10. Renderer classes (out of scope but enabled)

* **TTY renderer**

  * reflow `flow` content
  * live tail region
  * ellipsis handling
* **Plain renderer**

  * prints `append`
  * suppresses `put` unless desired
* **History / UI renderer**

  * ignores overflow rules
  * supports horizontal scroll, navigation
  * can reconstruct tables/trees over time

Layout knobs are **hints**, not destructive transforms.

---

## 11. What’s intentionally *not* in v1

* Partial row/field patches
* Vertical truncation rules
* Global ordering controls
* Strong typing beyond formats
* Snapshots / authoritative state sync
* ANSI escape sequences

---

## Mental model (one sentence)

> An append-only log plus a best-effort, keyed live cache—expressed as simple text commands—that can be rendered interactively or linearly without losing meaning.

If you want, next we can:

* write a **formal grammar**
* walk a **real example end-to-end** (build + progress + ranked table)
* or stress-test this against pathological cases (CI logs, SSH resize storms, muxing failures)

