# asm2-game
this is a game written in my vibecoded-programming language, i want to make this program fun to play and to see whether its worth to invest my time to actually do actual programming language dev in the near distant future

## JSON

Import [json.asm2](codebase/json.asm2) to convert JSON to and from native
asm2 documents. It imports `control.asm2` for `Result` and `catch!` and uses
Go's standard JSON library inline. No additional package installation is needed.

```asm2
import "codebase/json.asm2";

catch!(player, jsonParse(`{"name":"Ada","stats":{"hp":100}}`), problem, (
    say problem;
    ret;
));

var hp, 0;
get hp, player, "stats", "hp";
set player, sub(hp, 10), "stats", "hp";

var items, jsonArray();
jsonPush!(items, "key");
set player, items, "inventory";

catch!(output, jsonPretty(player), message, (say message; ret;));
say output;
```

| Call | Result |
| --- | --- |
| `jsonParse(text)`, `jsonLoad(path)` | `Result[Document,string]` |
| `jsonStringify(doc)`, `jsonPretty(doc)` | Compact or indented `Result[string,string]` |
| `jsonSave(path, doc)` | `Result[bool,string]` after creating or overwriting a file |
| `jsonValid(text)` | Whether this library can parse the input |
| `jsonArray()`, `jsonPush!(items, value);` | Create an empty array or append to an array variable |

Use `Document{}` for an empty object. Native `get`, `set` and `countof`
accept paths with string keys and zero-based indexes. Declare the
destination with the expected type. For optional fields use `var err, nil;`
then `try err, get hp, player, "stats", "hp";` to handle a missing or
mistyped value. Use a Document destination for null or nested values.
`jsonPush!` requires an array and panics on other types. After extending an
array retrieved from an object, use `set` to store it back.

The parser rejects duplicate keys, invalid UTF-8, trailing data and
nesting beyond 128 levels. Integer literals must fit the platform's
`int`. Decimal and exponent literals use `float`. Run
`lang run examples/json.asm2` for the [JSON tests](examples/json.asm2).
The [HTTP example](examples/http.asm2) sends an encoded document with
`.JSON(text)` and reads the response with `jsonParse(saved.Body())`.

## Pointers

Import [pointers.asm2](codebase/pointers.asm2) on its own. It uses the
[refs Go package](codebase/refs/refs.go) through the existing asm2 compiler.
Run `lang run examples/pointers.asm2` for [tested examples](examples/pointers.asm2).

```asm2
import "codebase/pointers.asm2";

var lives, 3;
addr!(p, int, lives);
call storeAt(p, sub(deref(p), 1));
say lives; // 2

construction Hero (name, string; hp, int;)
fn heal[Ptr[Hero] target] (
    setField!(target, hp, add(deref(target).hp, 10));
)

var player, Hero{name:"Ada", hp:5};
addr!(heroPtr, Hero, player);
call heal(heroPtr);
say player.hp; // 15
```

| Operation | asm2 |
| --- | --- |
| Take the address of a variable | `addr!(p, int, lives);` |
| Take the address of a field | `addr!(hp, int, player.hp);` |
| Capture one array or slice element | `addrIndex!(item, int, numbers, i);` |
| Read or write the target | `deref(p)` or `call storeAt(p, 42);` |
| Update a record field | `setField!(heroPtr, hp, 100);` |
| Allocate independent storage | `var owned, newPtr(42);` |
| Declare and check an empty pointer | `var empty, Ptr[int]{};` then `isNil(empty)` |

`addr!` captures a variable or field in getter and setter closures. Give
the pointer a fresh name. Use `addrIndex!` for indexed access so the index
is evaluated once. A copied pointer shares the original target. Reassigning
the pointer with `mov` changes where that copy points. A referenced local
stays alive after its function returns. Storage is garbage collected.

`Ptr[T]` is a typed library reference. The literal operators `&x` and `*p`,
pointer arithmetic and raw Go pointer arguments remain outside this API.
Keep the internal `handle` field private. Check `isNil` before accessing
an optional pointer. Null reads and writes panic. `setField!` reads and
writes the whole record, so synchronize shared updates across workers.

## HTTP and async/await

Run `lang run examples/http.asm2` to start a temporary local server, send
concurrent requests and check their responses. The [HTTP example](examples/http.asm2)
also shows how to write a server handler in asm2.

```asm2
import "codebase/http.asm2";
import "codebase/control.asm2";

var request, web.Get("http://127.0.0.1:8080/scores").Query("level", "1").Timeout(3000);
async!(pending, request);
// Do other work here, or start more requests.
await!(response, pending);
ifElse!(response.OK(), (
    say response.Body();
), (
    say response.Status(), response.Error();
));
```

The snippet expects a server on port 8080. For synchronous calls use
`var response, request.Send();`. Each builder returns a new request.

| Operation | API |
| --- | --- |
| Build a request | `web.Get(url)`, `web.Post(url, body)`, `web.Put(url, body)`, `web.Patch(url, body)`, `web.Delete(url)`, `web.New(method, url)` |
| Customize | `.Query(key, value)`, `.Header(key, value)`, `.Body(text)`, `.JSON(jsonText)`, `.Timeout(ms)` |
| Inspect a response | `.OK()`, `.Status()`, `.Header(key)`, `.Body()`, `.Error()` |
| Manage a future | `.Ready()`, `.WaitFor(ms)`, `.State()`, `.Cancel()`, `.Await()` |

`async!` starts immediately. Start several requests before awaiting any
to let them overlap. **Await blocks the calling thread of execution.** In
a game loop, start a request once outside the loop, check `pending.Ready()`
each frame and consume the result once when ready. Repeated awaits return
the stored result. `WaitFor` returns false on timeout and leaves work running.
`Cancel` interrupts the HTTP operation.

The default client timeout is 15 seconds. A successful response has a 2xx
status and a complete body. Errors retain the HTTP status and body when
available. Status zero means no response was received. Client responses
and incoming server requests are buffered up to 8 MiB. JSON helpers set
the content type and pass through the supplied text.

### Other asynchronous work

```asm2
import "codebase/http.asm2";

fn calculate[*tasks.Worker worker] -> int (
    push ret, mul(6, 7);
)
asyncCall!(job, @calculate);
await!(answer, job);
say answer; // 42
```

The HTTP import exposes Kit workers as `tasks`. Check `worker.Cancelled()`
inside long computations. Awaiting a panicked callback raises its panic
text in the caller, where `tryCatch!` can handle it.

### Local servers

Use `var [server, err], web.Listen("127.0.0.1:0", @route);` for an available
loopback port. Check `err` before using `server.URL()` and call
`server.Close()` when done. Each handler takes a `*web.Incoming` and
returns a `*web.Reply` via `web.Text(status, text)` or `web.JSON(status, jsonText)`.
Read `Method()`, `Path()`, `Query(key)`, `Header(key)`, `Body()` and
`Cancelled()` on the incoming request. Handlers run concurrently. Keep
drawing on the main thread and synchronize access to shared mutable state.
The listener serves plain HTTP.

## Objects, collections and threads

Import `"codebase/kit.asm2"` for classes, traits, bound methods, contextual
parameters, immutable snapshots, unions, comprehensions, higher-order
functions, collections and managed workers. See the [Kit guide](codebase/kit/README.md)
or run `lang run examples/kit.asm2` for working examples.

## Control flow

Import the library from the project root as shown below. From `examples/`,
use `import "../codebase/control.asm2";`. Wrap instruction blocks in
parentheses and keep the semicolons inside them.

```asm2
import "codebase/control.asm2";

var score, 0;
for!((var i, 0;), lt(i, 5), (add i, 1;), (
    if!(gt(i, 1), (add score, i;));
));
// score is 9

while!(gt(score, 0), (sub score, 1;));
doWhile!((add score, 1;), lt(score, 3));
ifElse!(eq(score, 3), (say "ready";), (say "waiting";));
```

- `for!((init), condition, (post), (body));` runs init once, checks the
  condition before each iteration and runs post after each body. Use
  `()` for an empty init or post.
- `while!(condition, (body));` checks first. `doWhile!((body), condition);`
  always runs the body at least once.
- `if!(condition, (body));` runs the body when true. Use
  `ifElse!(condition, (yes), (no));` to handle both outcomes.

Blocks share the caller's scope. Use fresh variable names or `mov` to
reuse an existing variable. The compiler rejects a macro inside another
call to the same macro. For nested loops, mix `for!` and `while!` or
put the inner loop in a separate function defined outside the outer loop.
Run `lang run examples/control.asm2` for tested examples.

## Deferred calls and errors

The same import provides optional values, error propagation and cleanup.
Run `lang run examples/errors.asm2` for a tested example using `strconv.Atoi`.

```asm2
import "codebase/control.asm2";

fn checkLives[int lives] -> Result[int,string] (
    match lt(lives, 0) (
        case TRUE (push ret, Err[int,string]("negative lives"); ret;)
    )
    push ret, Ok[int,string](lives);
)

fn startRound[int lives] -> Result[int,string] (
    deferScope;
    defer!((say "finished setup";));
    errdefer!((say "rolling back";));
    try!(count, checkLives(lives));
    push ret, Ok[int,string](count);
)

orelse!(initial, None[int](), 3);
catch!(remaining, startRound(initial), reason, (
    say reason;
    mov remaining, 0;
));
say remaining;
```

### Choosing a value

- `Option[T]` holds `Some(value)` or `None[T]()`. Use
  `orelse!(name, option, fallback);` to declare a value. Only a missing
  value triggers the fallback. Zero and false are valid values.
- `Result[T,E]` holds `Ok[T,E](value)` or `Err[T,E](problem)`. Supply
  both the success and error types. These are generic records with enum
  tags. Use the constructors to set the tag. For manual matching, inspect
  `.tag` against `OptionTag.Some`, `OptionTag.None`, `ResultTag.Ok` or
  `ResultTag.Err`. Read `.value` on success and `.problem` on error.
- `try!(name, result);` declares the success value or immediately returns
  the error. The enclosing function must return the same Result type.
- `catch!(name, result, problem, (handler));` handles an error locally.
  Assign a fallback to `name` in the handler or return early. Otherwise
  an Err leaves `name` at its type's zero value. Use fresh names for
  outputs and handler variables.

### Cleanup and panic recovery

Write `deferScope;` once before registering cleanup in each function,
closure or top-level program that uses it. It reserves the local name
`controlDeferredCall`. Each `defer!((body));` runs when that function
exits, including early return and panic. Use `errdefer!((body));` in
a Result-returning function for cleanup when its final result is Err.
An error handled locally and followed by Ok skips error-only cleanup.

Cleanup runs in reverse registration order. Blocks capture variables by
reference. Registrations inside loops accumulate until the function exits.
For per-iteration cleanup, call a separate function on each iteration.
An explicit process exit such as `os.Exit` bypasses deferred calls.

```asm2
import "codebase/control.asm2";

tryCatch!((
    """panic("lost connection")""", run;
), message, (
    say "Recovered", message;
));
```

`tryCatch!` runs its body in a closure. A panic unwinds that closure,
runs its deferred calls, and passes the panic text to the handler.
A `ret;` inside the body exits just that closure. For ordinary returned
errors use `try!` or `catch!`. The panic and error cleanup helpers rely
on the current asm2 Go backend's named return register, `asmRet`.

## Running tests

Run `lang run examples/tests.asm2` from the project root. To write another
test file under `examples/`, import the assertion keywords and use them at
the top level.

```asm2
import "../codebase/assert.asm2";

var lives, 3;
assertEqual "starting lives", lives, 3;
assertTrue "player is alive", gt(lives, 0);
assertFalse "game over", eq(lives, 0);
finishTests;
```

`assertEqual` takes a name, the actual value, and the expected value.
It compares types and contents using Go's `reflect.DeepEqual`. Failed
assertions print both values and let the remaining tests run. End the
file with `finishTests;` to print totals and exit with status 1 on failure.

### Assertion macros

The instruction macros `assertLength!` and `assertNotEqual!` check a
collection's length and compare two values for inequality. The programmable
macros `testCase!` and `testEach!` group checks and run a block for each
item in a collection. Put the block in parentheses.

```asm2
import "../codebase/assert.asm2";

var levels, [1, 2, 3];
testCase!("levels", (
    assertLength!("level count", levels, 3);
    assertNotEqual!("distinct endpoints", levels[0], levels[2]);
    testEach!(level, levels, (
        assertTrue fmt.Sprintf("level %d is positive", level), gt(level, 0);
    ));
));
finishTests;
```

Each `testEach!` declares its item in the caller's scope, so give each
loop a fresh item name. A `testCase!` prints a heading and shares the
assertion totals with the rest of the file.

### Unit tests

Run `lang run examples/unit_tests.asm2` to try the unit-test runner.
Each `unitTest!` runs immediately in its own closure, so separate tests
can reuse local names. Each test counts once even if several assertions fail.

```asm2
import "../codebase/assert.asm2";

unitTest!("losing a life", (
    var lives, 3;
    sub lives, 1;
    assertEqual "remaining lives", lives, 2;
    assertTrue "still playing", gt(lives, 0);
));

skipTest!("controller input", "requires a connected controller");
finishTests;
```

Use `testWith!(name, (setup), (body), (teardown));` for shared resources.
Variables declared in setup are visible to the body and teardown.
Teardown runs after the body, including after a failed assertion, an
early `ret;`, or a recovered panic. A panic in setup skips the body and
teardown. A panic in any phase fails that test and the runner continues.
Explicit process exits such as `os.Exit` stop the entire run.

Use `skipTest!` in place of a test to record its name and reason.
Call `finishTests;` once at the end to print assertion and unit totals.
The process exits with status 1 if any assertion or unit failed.
