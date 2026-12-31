# asm2-game
this is a game written in my vibecoded-programming language, i want to make this program fun to play and to see whether its worth to invest my time to actually do actual programming language dev in the near distant future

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
