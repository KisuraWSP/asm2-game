# Kit for asm2

Import `codebase/kit.asm2` from the game root. It registers the `kit`
alias for the Go package in this directory. Keep both files and package
together. If your module has a different name, adjust the alias path.
Run `lang run examples/kit.asm2` for the [complete examples](../../examples/kit.asm2).

## Classes, methods and traits

```asm2
import "codebase/kit.asm2";

class!(Hero, (name, string; hp, int;), hero, [string name], (
    push ret, Hero{name:name, hp:10};
));

fn damage[Hero h, int amount] -> Hero (
    sub h.hp, amount;
    push ret, h;
)
fn describe[Hero h, string prefix] -> string (
    push ret, fmt.Sprintf("%s%s has %d HP", prefix, h.name, h.hp);
)

var player, kit.New(hero("Ada"));
method!(hit, player, @damage);
trait!(Label, string, string);
implement!(label, Label, player, @describe);

hit.Invoke(3);
say label.Invoke("> "); // > Ada has 7 HP
```

`class!` declares the state record and a constructor function. Use
`kit.New` for a shared instance. Assigning the handle shares the instance.
`Get()` reads the state by value, `Set(value)` replaces it and
`Update(@function)` applies a one-argument transformation.

`method!` binds a function taking state and an argument. Calling `Invoke`
stores and returns the new state. A trait describes one operation with a
named contract, argument type and return type. Its implementation receives
the latest state and argument. Bind several traits to the same object for
multiple operations, or assign another implementation of the same trait
with `mov label, otherLabel;`. Use a record for multiple arguments.
These are library conventions. asm2 still uses its own visibility rules
and has no C# class inheritance or automatic method lookup here.

## Case classes, extensions and contextual parameters

```asm2
import "codebase/kit.asm2";

caseClass!(Rules, (bonus, int;));
fn harder[Rules r] -> Rules (add r.bonus, 2; push ret, r;)
fn award[Rules r, int base] -> int (push ret, add(base, r.bonus);)

var original, kit.Freeze(Rules{bonus:5});
var updated, original.With(@harder);
given!(score, updated.Get(), @award);
say score.Invoke(10); // 17
say original.Equal(updated); // false

fn shout[string word, string suffix] -> string (push ret, fmt.Sprint(word, suffix);)
extension!(greet, "Hello", @shout);
say greet.Invoke("!");
```

`caseClass!` declares a value record. Use `Freeze` to expose read-only
state with structural equality and copy-on-change via `With`. Copies are
shallow. Use value fields when you need full isolation. Nested pointers,
maps and slices may still share data. asm2 allows rebinding variables.

`given!` supplies the first parameter of a two-argument function once.
Each bound operation carries its own context. `extension!` uses the same
mechanism for a receiver. Both use explicit binding and `.Invoke(arg)`.
There is no compiler search for implicit parameters or added dot syntax.

## Unions, comprehensions and higher-order functions

```asm2
import "codebase/kit.asm2";

fn asText[int x] -> string (push ret, fmt.Sprint(x);)
fn literal[string s] -> string (push ret, s;)
var item, kit.Left[int,string](42);
say kit.Match(item, @asText, @literal);
mov item, kit.Right[int,string]("unknown");
say kit.Match(item, @asText, @literal);

var nums, [1, 2, 3];
forYield!(squares, n, nums, gt(n, 1), mul(n, n));
forPairs!(pairs, int, x, nums, y, nums, lt(x, y), add(mul(x, 10), y));
say squares, pairs; // [4 9] [12 13 23]

fn sum[int acc, int n] -> int (push ret, add(acc, n);)
say kit.Fold(squares, 0, @sum); // 13
```

`kit.Match` requires both handlers with a common result type and runs only
the selected one. `IsRight()` checks the active branch. Both comprehension
forms take a boolean guard and a projection. Use `TRUE` to keep every
element. `forPairs!` takes the result type and two independent sources,
evaluates both sources once and visits the right source for each left item.
Give the output and loop variables fresh names.

Pass a named function or closure with `@` to `kit.Map(xs, @transform)`,
`kit.Filter(xs, @predicate)`, `kit.FlatMap(xs, @expand)` or
`kit.Fold(xs, seed, @combine)`. FlatMap concatenates the returned slices.

## Collections

| Constructor | Operations |
| --- | --- |
| `kit.NewArrayList[string]()` | `Add`, `Get`, `Set`, `RemoveAt`, `Values` |
| `kit.NewHashMap[string,int]()` | `Put`, `Get`, `ContainsKey`, `Remove` |
| `kit.NewHashSet[string]()` | `Add`, `Contains`, `Remove` |

All three have `Size()` and `Clear()`. List indexes start at zero and
invalid indexes panic. `Values()` returns a shallow snapshot. Map lookups
use `var [value, found], scores.Get("Ada");`. Set insertion returns false
for duplicates. Keys and set elements must support Go equality.

## Managing workers

```asm2
import "codebase/kit.asm2";
import "codebase/control.asm2";

fn background[*kit.Worker worker] (
    while!(worker.Sleep(100), (
        say "tick";
    ));
)
var task, kit.StartThread(@background);
task.Cancel();
task.Join();
say task.State(); // cancelled
```

Use `kit.Start(@callback)` for a goroutine. `kit.StartThread(@callback)`
pins the goroutine to one OS thread throughout the callback. Keep window
and drawing calls on the game's main thread.

- `Cancel()` requests cancellation. Check `worker.Cancelled()` between
  units of work or use `worker.Sleep(milliseconds)`, which returns false
  on cancellation. Blocking calls that ignore cancellation can keep running.
- `Join()` waits for completion. `JoinFor(milliseconds)` returns false
  on timeout and leaves the worker running. Join before exiting the program.
- `State()` reports `running`, `cancelling`, `cancelled`, `completed` or
  `failed`. A panic in the callback sets `failed` and stores its text in
  `Failure()`. Cancellation before completion wins over a normal return.
- Thread handles support concurrent access. Objects and collections require
  single ownership or external synchronization. Read a worker's captured
  output only after a successful join.

Run `go test -race ./codebase/kit` to check the worker lifecycle.
