# asm2-game
this is a game written in my vibecoded-programming language, i want to make this program fun to play and to see whether its worth to invest my time to actually do actual programming language dev in the near distant future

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
