# asmx

**asmx** is this project's command-line companion for asm2. It discovers
and runs build scripts, lists macro declarations and generates editable
wrappers around macros, programmable macros and keywords.

The existing `lang` executable runs the asm2 code. No compiler changes,
global installation or shell aliases are needed. Use the Go toolchain
specified by [go.mod](../../go.mod) and put `lang` on your PATH.

## Build the game

From the repository root, run any of these commands.

```sh
lang run build
lang run build -- --list
lang run build -- --plan release
lang run build -- release
```

The first command checks [main.asm2](../../main.asm2) and builds
`dist/asm2-game`. Launch it separately with `./dist/asm2-game`.
The `--` after `build` tells `lang` to pass the remaining arguments to
the build program.

| Target | What runs |
| --- | --- |
| `check` | Compiler check of the game entry point |
| `game` (default) | `check`, then compilation to `dist/asm2-game` |
| `test` | Extension examples and Go tests for asmx and the build system |
| `tools` | Compile this CLI to `dist/asmx` |
| `release` | `test`, `check`, `game`, then report the output path |

## Discover the build script with asmx

```sh
go run ./cmd/asmx build --list
lang run build -- tools
./dist/asmx build --plan release
./dist/asmx build check game
./dist/asmx build -f build/main.asm2 game
```

`lang run build` uses normal directory resolution to run
[build/main.asm2](../../build/main.asm2). The separate `asmx build`
command searches from the current directory up to the filesystem root
and chooses the nearest `build/main.asm2`. For example, from `examples/`
run `../dist/asmx build check`. Use `-f FILE` before other arguments
to select a specific script. Set `ASMX_LANG` to an absolute executable
path to choose the compiler for asmx and the build plan's Lang calls.

The usual `lang build .` command still compiles the game's entry point
directly. It does not run the build script.

## Write a build program

This is a minimal replacement for `build/main.asm2` in a project with the
same layout. The script is ordinary asm2. Compute names and paths with
expressions, use macros to generate targets and put work in target bodies.

```asm2
import "../codebase/build.asm2";

buildProject "..";
var output, filepath.Join("dist", "demo");

target!("check", (
    buildPlan.Lang("check", "main.asm2");
));

program!("app", "main.asm2", output);
dependsOn "app", "check";

target!("all", (
    say "Built", output;
));
dependsOn "all", "app";
buildDefault "all";
```

- `buildProject "..";` creates the local `buildPlan` once. The working
  directory for its commands is relative to the script directory.
  Ordinary asm2 file operations still use the script directory.
- `target!("name", (body));` registers a closure. It can read variables
  declared earlier. Use `buildPlan.Command("go", "test", "./...");` for
  tools or `buildPlan.Lang("run", "examples/extensions.asm2");` for asm2.
  Pass each argument separately. Commands run without a shell.
- `program!("name", source, output);` registers a binary build. For a
  multi-step target, put `buildProgram "main.asm2", "dist/demo";` in
  its body. Output directories are created automatically.
- `dependsOn "app", "check";` adds one prerequisite. Use
  `buildPlan.Depends("all", "check", "test");` for multiple prerequisites.
  A target may be declared before its dependencies.
- `buildDefault "all";` goes last. Requested targets run sequentially
  in dependency order. Shared dependencies run once per invocation.
  Each new invocation runs the requested graph again.

Use `--list` to inspect targets and `--plan [TARGET ...]` to preview the
order. Both evaluate the script's top-level declarations. Keep side effects
inside targets and only run trusted build scripts. The planner rejects
duplicate names, missing dependencies and cycles before running the selected
graph. A failed command stops its target and the rest of the build.

The [asm2 helpers](../../codebase/build.asm2) import the local
[Go runtime](../../codebase/buildsys/plan.go). When moving them to a different
Go module, update the `asm2/codebase/buildsys` alias path accordingly.

## List and extend macros

Use `./dist/asmx` after building the tools target, or substitute
`go run ./cmd/asmx` from the repository root.

```sh
./dist/asmx help
./dist/asmx list codebase/control.asm2
./dist/asmx wrap -mode trace codebase/control.asm2 while loggedWhile
./dist/asmx wrap -mode trace -o codebase/logged.asm2 codebase/control.asm2 while loggedWhile
```

`list` reads declarations in the named file. `wrap` generates a new
declaration forwarding the original parameters. By default it prints
the source. With `-o` it calculates imports relative to the new file
and refuses to overwrite existing files. The generated file imports
the target library, including any top-level instructions it contains.

After generating `codebase/logged.asm2`, a root-level program can use it.

```asm2
import "codebase/logged.asm2";
var n, 0;
loggedWhile!(lt(n, 3), (add n, 1;));
say n;
```

Put flags before `FILE TARGET NEW_NAME`. Use `-kind macro`,
`-kind defmacro` or `-kind keyword` to change the wrapper's declaration
form. By default it keeps the original kind.

| Mode | Behavior |
| --- | --- |
| `around` (default) | Insert asm2 instructions from `-before` and `-after` |
| `guard` | Add an initial boolean argument named `enabled` |
| `trace` | Log entry and completion |
| `time` | Print the elapsed duration |

For example, preview a keyword with extra logging.

```sh
./dist/asmx wrap -before 'say "checking";' -after 'say "done";' codebase/assert.asm2 assertTrue loggedAssert
```

Use the output form's parameter syntax in hooks. An early return can skip
an after hook. The compiler rejects recursive expansion of the same helper.
Use `-lib PATH` to locate [extensions.asm2](../../codebase/extensions.asm2)
outside the default layout. See [examples/extensions.asm2](../../examples/extensions.asm2)
for manually written wrappers and `lang run build -- test` to run the tooling tests.
