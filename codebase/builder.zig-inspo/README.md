# builder.zig-inspo

Write an asm2 function that describes a build graph. The builder resolves
the requested steps first, then executes their dependencies in order.
The design takes inspiration from the [Zig build system](https://ziglang.org/learn/build-system/).
It uses the existing asm2 compiler and Go toolchain. Zig is optional and
the original `lang run build` workflow stays independent.

## Try the game build

Run from the repository root.

```sh
lang run build.zig-inspo.asm2 -- --help
lang run build.zig-inspo.asm2 -- --plan install run -Dchecked
lang run build.zig-inspo.asm2
lang run build.zig-inspo.asm2 -- test
lang run build.zig-inspo.asm2 -- run
```

The default step installs the game in `zig-out/bin/`. The run step builds
and starts a temporary executable. Request `install run` to do both with
one compilation. With the existing asmx CLI you can also use
`./dist/asmx build -f build.zig-inspo.asm2 --plan install`.

## Write a build script

Copy [the asm2 entry point](../builder.zig-inspo.asm2) and its sibling
`builder.zig-inspo/` Go package into `codebase/`. The alias assumes
`module asm2` in go.mod. Adjust the alias for a different module.
Save this script in the project root as `build.zig-inspo.asm2`.

```asm2
import "codebase/builder.zig-inspo.asm2";

fn build[*builder.Build b] (
    var name, b.Option("name", "demo", "Executable filename");
    var app, b.AddExecutable(name, "main.asm2");
    b.InstallArtifact(app);

    var launch, b.Step("run", "Launch the app");
    launch.DependOn(b.AddRunArtifact(app));

    var checks, b.Step("check", "Check program syntax and types");
    checks.DependOn(b.AddSystemCommand("lang", "check", "main.asm2"));
    var checked, b.BoolOption("checked", FALSE, "Check before building");
    match checked (
        case TRUE (app.Step().DependOn(checks);)
    )
)

zigBuild build;
```

The [game script](../../build.zig-inspo.asm2) uses an asm2 test step instead.
All paths are relative to the script directory. Configuration runs even in
help and preview modes. Put work that changes files inside a step.

## Configure a project with AON

The [game script](../../build.zig-inspo.asm2) reads [build.aon](../../build.aon)
using asm2's native `load` instruction. Validate it with `lang check build.aon`.

```aon
.{
    .name = "asm2-game",
    .entry = "main.asm2",
    .checked = FALSE,
    .tests = ["examples/extensions.asm2"],
}
```

Edit these fields to change the binary name, source, default test policy
or test programs. The script uses the name and checked flag as defaults,
so `-Dname=demo -Dchecked=true` overrides them for one invocation.
The test list runs in order when selecting `test` or enabling checks.

For a custom schema, give the build function a second parameter of type
`Document` and finish the script with `zigBuildAON build, "build.aon";`.
Read fields using `get` and `countof`. The script defines which fields
are required. Existing single-argument scripts still use `zigBuild build;`.

## Persistent caching

Run the same command twice. On the second run, look for `[cached] compile`
and `[cached] install`. The final `==> install` is the grouping step.

```sh
lang run build.zig-inspo.asm2
lang run build.zig-inspo.asm2
lang run build.zig-inspo.asm2 -- --rebuild
lang run build.zig-inspo.asm2 -- --no-cache
lang run build.zig-inspo.asm2 -- --cache-dir .my-build-cache
```

- The default cache lives in `.zig-inspo-cache/` beside the script. Each
  entry has a `step.aon` receipt containing the input key and output digest.
  Compiled entries also store a binary. Keep this directory local and trusted.
- Each build still runs the build script, transpiles selected programs and
  checks Go dependency build IDs. Matching generated source, toolchain
  settings, dependencies, target and profile let the builder skip the final
  compile and link. A change to a comment that leaves generated code
  unchanged can reuse the same binary.
- Output bytes and permissions are checked on reuse. A missing or damaged
  install is copied again from the cache. A missing or damaged cache entry
  is regenerated. Changing the install prefix can reuse a compiled artifact.
- Tests, run steps and ordinary custom actions execute whenever selected.
  Use `--rebuild` to refresh selected entries or `--no-cache` to bypass
  this cache for one invocation. These flags leave Go's own cache alone.
  Use a refresh for external changes invisible to Go, such as native SDKs.
- The cache has no automatic eviction. You can remove its directory between
  builds. Avoid concurrent writes to the same output or cache directory.

### Cache a generator

For deterministic actions and system commands, declare a recipe version,
all file inputs and at least one file output. For example, inside the
two-argument game build function, after declaring `game`:

```asm2
closure generate[] (
    var versionName, "";
    get versionName, config, "name";
    writefile "generated-name.txt", versionName;
)
var step, b.AddAction("generate name", @generate);
step.Cache("name-v1");
step.Input("build.aon");
step.Output("generated-name.txt");
game.Step().DependOn(step);
```

Only successful steps with the declared outputs present are recorded.
Custom outputs stay in place. If you delete one, the generator runs again.
Use unique labels and change the version when the recipe or its non-file
inputs change. For example, include a custom option's value in the version
with `fmt.Sprint("name-v1-", name)`. The builder cannot infer dependencies
from a closure or shell command. Declare individual files, not directories.
Use `game.Step().Input(path);` for extra compile inputs.

## Options

| Argument | Effect |
| --- | --- |
| `--help` or `--list` | Show public steps, option names and defaults |
| `--plan` | Show the selected dependency order without executing actions |
| `--prefix DIR` or `-p DIR` | Choose the installation directory |
| `-Dname=my-game` | Override the filename declared by the example |
| `-Dchecked` or `-Dchecked=false` | Toggle the example's conditional dependency |
| `-Dtarget=linux/amd64` | Select a Go OS/architecture pair |
| `-Doptimize=Default` | Use normal Go build settings |
| `-Doptimize=Debug` | Disable Go optimizations and inlining |
| `-Doptimize=ReleaseSmall` | Trim paths and strip debug and symbol tables |
| `-- arg1 arg2` | Pass the rest of the arguments to run artifacts |

The first `--` on the command line belongs to `lang`. For example, this
runs a [small console program](testdata/main.asm2) and prints its argument.

```sh
lang run codebase/builder.zig-inspo/testdata/build.asm2 -- run -- "hello world"
```

The builder uses `lang transpile` followed by `go build` on cache misses.
Set `ASMX_LANG` to select another compiler executable. Target support depends
on the Go toolchain and project dependencies. Raylib and other native
dependencies may require a cross C compiler and target libraries. Tests and
system commands run on the host. Cross-target executable runs are rejected.

## Step API

| Operation | Purpose |
| --- | --- |
| `b.Step(name, description)` | Publish a command-line step |
| `step.DependOn(other)` | Require another step first |
| `b.AddExecutable(name, source)` | Declare an executable with a compile step accessible via `.Step()` |
| `b.InstallArtifact(app)` | Attach a binary install to the default install step |
| `b.InstallFile(source, destination)` | Install a file at a prefix-relative path |
| `b.InstallStep()` | Access the default install step |
| `b.AddRunArtifact(app)` | Create a run step that depends on compilation |
| `b.AddTest(path)` | Create a step running `lang run` on a test program |
| `b.AddSystemCommand(tool, args...)` | Create a command step without shell parsing |
| `b.AddAction(label, @callback)` | Defer a zero-argument asm2 function or closure until execution |
| `b.Target()`, `b.Optimize()`, `b.Prefix()` | Read the selected configuration |

For example, attach this inside the build function after declaring `app`
to generate a source file before compilation.

```asm2
closure generate[] (
    writefile "generated-version.asm2", "var version, 1;";
)
app.Step().DependOn(b.AddAction("generate version", @generate));
```

Import the generated file in your program to use it. The example overwrites
that file each time the step runs. Use a dedicated generated path.

Actions run sequentially once per requested graph. Cycles, unknown steps,
unknown options and duplicate output destinations produce errors.
Temporary work files are cleaned up after each invocation. The persistent
cache and installed outputs remain available.
Run `go test ./codebase/builder.zig-inspo` for graph and compiler tests.
