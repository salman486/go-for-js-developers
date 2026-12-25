# Lesson 01: Hello Go: a compiled binary vs a JS engine

## Go Binary vs Node

Welcome to your first Go. You already know JavaScript and TypeScript very well, so this course never explains Go alone. Every idea is put next to what Node does, and every lesson ends with an honest verdict: when Go is the better tool, and when Node is already enough.

Every number and every piece of terminal output in this lesson was produced on one machine (Linux x86_64, 16 cores, **Go 1.27.5**, **Node v20.20.1**). Your own numbers will be a little different each time you run the commands. That is normal.

### The big picture: a translator vs a printed translation

Imagine you wrote a book in English and your readers only speak Japanese. You have two choices.

**Choice 1:** you send a live translator to every reader. The translator opens your English book and translates it aloud, page by page, every single time someone wants to read it. Every reader needs a translator in the room.

**Choice 2:** you translate the whole book once, at home, print it in Japanese, and hand out the printed copy. Readers need nothing except the book.

Node is choice 1. You ship `main.js` (the English book), and every machine that runs it needs `node` installed (the translator). The translating happens while the program is running.

Go is choice 2. The command `go build` translates your code once into the language the CPU itself speaks, and writes the result into one file. That file is called a **binary** (or an **executable**). You ship that one file. The target machine does not need Go.

### What Node really does (checked on this Node)

Node's engine is called **V8**. When you run `node main.js`, V8 first turns your JavaScript into a compact list of simple instructions called **bytecode**, and a part of V8 called **Ignition** executes that bytecode one instruction at a time. The V8 team writes: "All JavaScript code is first compiled to ignition bytecode, and executed by interpreting it." ([v8.dev/blog/maglev](https://v8.dev/blog/maglev))

When V8 notices that a function runs very often, it translates that one function into real CPU instructions while your program keeps running. This is called **JIT compilation** ("just in time"), and the compiler that does it here is called **TurboFan**. V8 has other compilers between these two; you don't need them today.

You can watch both happen on your own machine:

```
node --print-bytecode --print-bytecode-filter=add -e 'function add(a,b){return a+b}; add(1,2)'
node --trace-opt -e 'function add(a,b){return a+b}; let s=0; for(let i=0;i<1e6;i++) s=add(s,i);'
```

The first prints the bytecode of `add` (three instructions: `Ldar a1`, `Add a0, [0]`, `Return`). The second prints `completed optimizing ... <JSFunction add ...> (target TURBOFAN)`: the function ran a million times, so V8 compiled it.

### What Go does instead

Go does all the translating **before** the program runs. Nothing is left to translate at run time: your functions are stored in the file as CPU instructions (you will look at them in a later step). The price is one extra step for you: the code must be compiled before it can run.

```mermaid
graph TD
  subgraph Node
    A[main.js] --> B[node starts V8]
    B --> C[Ignition runs bytecode]
    C -->|hot function| D[TurboFan makes CPU code]
  end
  subgraph Go
    E[main.go] --> F[go build: compile and link]
    F --> G[stats: one binary file]
    G --> H[the OS runs it directly]
  end
```

### One surprise: Go still has a runtime

"No interpreter" does not mean "nothing but your code". Think of a camping van compared with a hotel. In a hotel (Node), the kitchen and the cleaning staff belong to the building, and you just bring yourself. A camping van (a Go binary) carries its own small kitchen wherever it drives.

The small kitchen is the **Go runtime**: a piece of Go's own code that the build step copies into every binary. It contains, among other things, the **scheduler** (it decides which piece of your program runs on which CPU thread) and the **garbage collector** (it frees memory you no longer use, like V8's). In this lesson you will only prove that they are inside the file. How they work is for later lessons.

### The second big difference: types are fixed

In JavaScript a variable is a box that accepts anything: a number now, a string later. And all numbers are one type, `number`.

In Go every box has a label written on it at compile time: `int`, `float64`, `string`, `bool`, and the compiler refuses to put the wrong thing in. It is like TypeScript, with two differences you will feel today. First, the check is not optional and cannot be switched off. Second, Go never converts between types silently: you must write every conversion yourself.

### The files

| File | What it is | Node equivalent |
|---|---|---|
| `go.mod` (`lesson-01/agent-1/go.mod:1-3`) | names the project and the Go version | `package.json` |
| `main.go` (`lesson-01/agent-1/main.go:1-36`) | the program: a tiny "request stats" report | `main.js` (`lesson-01/agent-1/main.js:1-25`), the same program for Node |

> **Try it yourself:**
> ```
> cd lesson-01/agent-1
> go run .
> node main.js
> ```

If the shell says `go: command not found`, Go is not installed or not on your `PATH` yet: see https://go.dev/doc/install.

You should see this from `go run .`:

```
service: orders-api | int division: 45
requests=1200 failed=0 region="" healthy=false
bytesSent=9000000000 retries=0
avg=45.27 ms, errorRate=0.00%, service=orders-api
54321 is int | 45.2675 is float64 | 0 is uint8 | 9000000000 is int64
```

And this from `node main.js`:

```
service: orders-api | division: 45.2675
requests=1200 failed=undefined region=undefined healthy=undefined
bytesSent=9000000000 retries=256
avg=45.27 ms, errorRate=NaN%, service=orders-api
54321 is number | 45.2675 is number | 256 is number | 9000000000 is number
1200 10 52
```

Same program, and already four lines differ. The steps explain each difference.

**Gloss**

- **binary / executable** — *"binary" means made of two things; computers store everything as 0s and 1s*. *Here*: a file that holds CPU instructions, ready to be started by the operating system, as opposed to a text file with source code.
- **compile** — *to collect and put together*. *Here*: to translate source code into CPU instructions before running it. The program that does it is the **compiler**.
- **interpreter** — *a person who translates speech live*. *Here*: a program that reads instructions and carries them out one by one while the program runs. Ignition is V8's interpreter.
- **bytecode** — *code made of small numbered instructions, about one byte each*. *Here*: V8's own in-between format, simpler than JavaScript but not yet CPU instructions.
- **JIT (just in time)** — *arriving exactly when needed, not earlier*. *Here*: compiling a function to CPU instructions during the run, at the moment V8 sees it is used a lot.
- **hot (function)** — *warm from being used a lot*. *Here*: a function that is called very often, so it is worth compiling.
- **runtime** — *the time while a program runs*. *Here*: also the name for the helper code that works beside your code during that time (scheduler, garbage collector).
- **scheduler** — *someone who makes a timetable*. *Here*: the part of the Go runtime that decides what runs when and on which CPU thread.
- **garbage collector** — *the service that takes away rubbish*. *Here*: code that finds memory your program no longer uses and frees it.
- **link** — *to join things together, like a chain*. *Here*: the last part of a build, which joins your compiled code and the runtime into one file.
- **verdict** — *the decision a judge gives at the end of a trial*. *Here*: the conclusion at the end of each lesson about when Go is worth it.

### 1. go.mod vs package.json

`lesson-01/agent-1/go.mod:1-3`

Before any Go code, look at the smallest file of the project. Think of the name plate on an office door: it does no work, it only says who is inside. `go.mod` is that plate for a Go project.

A folder with a `go.mod` file is called a **module**. It was created with one command, and you never need to write it by hand:

```
go mod init learn-go/lesson-01/agent-1
```

Line 1 (`lesson-01/agent-1/go.mod:1`) is the module's name (its **module path**). Real projects use an address such as `github.com/you/project`, so other code can import them. For a local exercise any name works.

Line 3 (`lesson-01/agent-1/go.mod:3`) is the Go version this module needs. `go mod init` wrote `1.27.5` because that is the Go installed here. It is a real minimum: in a test, a `go.mod` asking for `go 1.99` made this toolchain stop with `go.mod requires go >= 1.99 (running go 1.27.5; GOTOOLCHAIN=local)`.

The whole Go toolbox is one program called `go`, with sub-commands. Here is how it maps to what you know:

| You want to… | Node | Go |
|---|---|---|
| start a project | `npm init` → `package.json` | `go mod init <name>` → `go.mod` |
| run the code | `node main.js` | `go run .` |
| make something to deploy | (ship the sources + install Node) | `go build -o stats .` |
| list dependencies | `dependencies` in `package.json` | `require` lines in `go.mod` (none yet) |

There is no `node_modules` folder here and nothing was downloaded. This lesson uses only the **standard library**, the packages that come with Go itself.

The file is not optional. In a folder without it, both `go run .` and `go build .` answered: `go: go.mod file not found in current directory or any parent directory; see 'go help modules'`.

**Gloss**

- **module** — *one self-contained part that can be combined with others (like furniture modules)*. *Here*: a folder of Go code with a `go.mod` at its top; Go's unit of "a project".
- **toolchain** — *a set of tools used one after another, like links of a chain*. *Here*: the `go` program with its compiler, linker and helpers.
- **standard library** — *the books every branch of a library has*. *Here*: the packages shipped with Go (`fmt`, `os`, `net/http`, …), usable without downloading anything.
- **deploy** — *to move soldiers or equipment into position*. *Here*: to put your program on the machine where it will really run.

### 2. package main and go run

`lesson-01/agent-1/main.go:1-7`

With the name plate on the door, open the program itself. Think of a theatre play: every play needs one fixed moment where the curtain opens. In Node that moment is simply the first line of the file. Go wants it to be named.

Line 1 (`lesson-01/agent-1/main.go:1`) says which **package** this file belongs to. A package is Go's word for a folder of code that belongs together. The name `main` is special: it tells the compiler "build a program you can start", not a library.

Line 3 (`lesson-01/agent-1/main.go:3`) imports the package `fmt` (short for "format") from the standard library. It is your `console.log` for today. It is the same idea as `import fmt from "fmt"`, and you then call things through the package name: `fmt.Println`.

Line 7 (`lesson-01/agent-1/main.go:7`) is the curtain: `func main()`. Execution starts there. Code cannot float freely at the top of the file as in `main.js` (`lesson-01/agent-1/main.js:1-11`); only declarations may live outside functions.

Now the command you already ran, `go run .`. The dot means "the package in this folder". The command looks like `node main.js`, but it works very differently. Go's own help says: "Run compiles and runs the named main Go package." So it builds a real binary, puts it in a temporary folder, starts it, and you only see the output.

You can catch it doing that:

```
go run -work .
```

On this machine the first line printed was `WORK=/tmp/go-build2397664319`: the temporary build folder, which `-work` asks Go to show and keep. A small test program that printed its own path showed `/tmp/go-build2612551239/b001/exe/agent-1`. So even with `go run`, what runs is a compiled binary, never your source text.

Takeaway: `go run` is for the daily edit-and-try loop, `go build` is for making the file you deploy.

**Gloss**

- **package** — *a wrapped parcel of things that go together*. *Here*: all `.go` files of one folder, compiled as one unit and imported under one name.
- **entry point** — *the door where you enter a building*. *Here*: the place where execution begins, `func main()` in package `main`.
- **declaration** — *a formal announcement*. *Here*: a line that introduces a name (`var`, `const`, `func`, `import`), as opposed to a line that does something.

### 3. var, := and zero values

`lesson-01/agent-1/main.go:8-14`

Inside `main`, the program first sets up its data. Picture a warehouse where every box gets a label when it is created ("screws only") and the label can never change. That is a Go variable: a box with a fixed **type**.

Go has two ways to make a box, and you will use both all the time.

The long form is `var name type = value`, as on line 8 (`lesson-01/agent-1/main.go:8`). The type comes after the name, just like TypeScript's `let requests: number`, only without the colon.

The short form is `name := value`, as on line 12 (`lesson-01/agent-1/main.go:12`). Go looks at the value and picks the type itself: `54321` gives an `int`. This is the form you will type most. It only works inside functions; at the top of a file, `x := 5` failed here with `syntax error: non-declaration statement outside function body`.

Now the important part, lines 9-11 (`lesson-01/agent-1/main.go:9-11`): three boxes with no value given. In JavaScript (lines 4-6 of main.js (`lesson-01/agent-1/main.js:4-6`)) these are `undefined`. Go has no `undefined`. Every type has a **zero value**, and an empty declaration gets it:

| Type | Zero value | What `main.js` printed |
|---|---|---|
| `int`, `float64`, all numbers | `0` | `undefined` |
| `string` | `""` (empty text) | `undefined` |
| `bool` | `false` | `undefined` |

That is why Go printed `failed=0 region="" healthy=false`. It is also why the error rate is `0.00%` in Go but `NaN%` in Node: `undefined / 1200` is `NaN`, while `0 / 1200` is just `0`.

Finally `const` on line 5 (`lesson-01/agent-1/main.go:5`). Careful, it is stricter than JS `const`. In JS, `const` means "this name is never re-assigned". In Go, the value must also be known **while compiling**. In a test, `const n = len(os.Args)` was refused with `len(os.Args) (value of type int) is not constant`. For a value computed at run time that should not change, Go simply uses a normal variable.

Takeaway: a number, string or bool in Go always holds a real value of its type, never `undefined`.

One honest limit, so you don't overestimate this: some Go types (pointers, maps, functions, and a few more you will meet from lesson 3) have the zero value `nil`, which means "points to nothing". Using a `nil` pointer still crashes the program while it runs, much like reading a property of `undefined` in JS. Zero values remove `undefined` for plain values; they do not remove every "nothing here" bug.

**Gloss**

- **type** — *a kind or category*. *Here*: the label that says what a variable may hold and how many bytes it takes.
- **zero value** — *the "nothing yet" value*. *Here*: the default Go gives a variable when you don't give one: `0`, `""`, `false`.
- **infer** — *to work something out from clues*. *Here*: the compiler choosing the type from the value on the right of `:=`.
- **NaN** — *short for "Not a Number"*. *Here*: the special float value JavaScript produces when arithmetic has no sensible answer.
- **nil** — *Latin for "nothing"*. *Here*: the zero value of pointers and a few other types: "this points to no value". Go's closest relative of `null`.

### 4. Sized numbers, explicit conversions

`lesson-01/agent-1/main.go:16-19`

The boxes from the last step did not only have a kind, some had a **size** in their name. Think of a car's mileage counter with a fixed number of wheels: after `999999` it rolls over to `000000`. Go's integer types are counters with a fixed number of binary digits.

JavaScript gives you one `number` type, a 64-bit floating-point value. Go gives you a family and makes you choose:

| Go type | What it holds |
|---|---|
| `int` | a whole number; 64 bits on this machine (the Go spec allows 32 or 64 depending on the platform) |
| `int64` | a whole number, always 64 bits: up to 9223372036854775807 |
| `uint8` | a whole number with 8 bits and no minus sign: 0 to 255 |
| `float64` | a number with decimals; the same format as a JS `number` |

Line 14 (`lesson-01/agent-1/main.go:14`) puts `255` in a `uint8`, the highest value it can hold, and line 16 (`lesson-01/agent-1/main.go:16`) adds one. Go printed `retries=0`; Node printed `retries=256`. The counter rolled over. The Go spec says unsigned integer operations "discard high bits upon overflow, and programs may rely on 'wrap around'". No error and no warning: this happens silently while the program runs.

The compiler only catches the case it can see in advance. Writing `var c uint8 = 256` failed here with `cannot use 256 (untyped int constant) as uint8 value in variable declaration (overflows)`.

Next, line 21 (`lesson-01/agent-1/main.go:21`) prints `totalMs/requests`. Both are `int`, so the result is an `int`: Go printed `45`, Node printed `45.2675`. Dividing two integers throws the decimals away.

To get the real average, line 18 (`lesson-01/agent-1/main.go:18`) converts both sides first: `float64(totalMs) / float64(requests)`. `float64(x)` looks like a function call but it is a **conversion**. Go never does this for you, not even between `int` and `int64`: in a test, `a + b` with those two types failed with `mismatched types int and int64`.

> **Try it:** uncomment line 32 (`lesson-01/agent-1/main.go:32`) and run `go run .` again. Expected:
> ```
> ./main.go:32:14: invalid operation: totalMs / avgMs (mismatched types int and float64)
> ```
> Comment it out again before the next step.

Now look at line 25 of main.js (`lesson-01/agent-1/main.js:25`): `"5" * "2"` gives `10` and `"5" + 2` gives `"52"`. JavaScript guesses what you meant. Go refuses to guess.

**Gloss**

- **wrap around / roll over** — *to go past the end and start again from the beginning, like a clock after 12*. *Here*: 255 + 1 in a `uint8` becomes 0.
- **overflow** — *water running over the edge of a full glass*. *Here*: a result too big for the type's number of bits.
- **unsigned** — *without a sign*. *Here*: a number type with no minus, so all bits are used for 0 and up (the `u` in `uint8`).
- **floating-point** — *the decimal point can "float" to any position*. *Here*: the way computers store numbers with decimals, in a fixed number of bits.
- **conversion** — *changing something into another form*. *Here*: `float64(x)`, making a new value of another type from `x`.
- **coercion** — *forcing someone to do something*. *Here*: JavaScript's habit of silently converting types (`"5" * "2"`). Go has none.

### 5. Printing with fmt

`lesson-01/agent-1/main.go:21-26`

The numbers are computed, now they must be shown. Think of a form letter: "Dear ____, you owe ____ euros." The text is fixed, the gaps are filled in later. `fmt.Printf` works exactly like that, and the gaps are called **verbs**.

First the simple one. `fmt.Println` on line 21 (`lesson-01/agent-1/main.go:21`) is `console.log`: it prints its arguments with a space between them and ends the line.

`fmt.Printf` on lines 22-26 (`lesson-01/agent-1/main.go:22-26`) is what you use where JavaScript has template strings. Go has no `${...}` inside strings. You write a verb, starting with `%`, where each value should go, and pass the values afterwards, in the same order.

| Verb | Meaning | Seen in the output |
|---|---|---|
| `%d` | a whole number | `requests=1200` |
| `%s` | a string | `service=orders-api` |
| `%q` | a string in quotes (good for seeing an empty one) | `region=""` |
| `%.2f` | a float with 2 decimals, like `toFixed(2)` | `avg=45.27` |
| `%v` | "the value, in its default look"; works for any type | `healthy=false` |
| `%T` | the **type** of the value, like `typeof` but exact | `54321 is int` |
| `%%` | a real percent sign | `0.00%` |

Two details are easy to miss. `Printf` does not end the line for you, so every format ends with `\n` (in a test, `Printf("a")` then `Printf("b\n")` printed `ab` on one line). And line 25 (`lesson-01/agent-1/main.go:25`) shows `%T` answering the question "what did `:=` choose?": `totalMs` is `int`, `avgMs` is `float64`. Compare with `typeof` on line 20 of main.js (`lesson-01/agent-1/main.js:20`), which can only say `number` four times.

One honest gotcha: the format text is checked while the program runs, not by the compiler. A test with `fmt.Printf("%d\n", "oops")` compiled fine and printed `%!d(string=oops)`. The separate checker `go vet .` did catch it: `fmt.Printf format %d has arg "oops" of wrong type string`.

Takeaway: when unsure, use `%v` for the value and `%T` for the type. They work on everything.

**Gloss**

- **verb (format verb)** — *in grammar, the action word*. *Here*: a `%` code such as `%d` that says how to print one value.
- **template string** — *a pattern with gaps to fill in*. *Here*: JavaScript's backtick strings with `${...}`.
- **gotcha** — *from "got you!"*. *Here*: a surprising behaviour that catches people.
- **vet** — *to examine something carefully before accepting it*. *Here*: `go vet`, a tool that looks for likely mistakes the compiler allows.

### 6. Experiments: the strict compiler

`lesson-01/agent-1/main.go:28-35`

You have seen Go refuse one line already. Think of a strict building inspector who checks the whole house before anyone may move in, and who also complains about a room that has no door. Go's compiler is that inspector, and this step lets you meet it twice more.

> **Try it (Experiment 1):** uncomment line 29 (`lesson-01/agent-1/main.go:29`) and run `go run .`. Expected:
> ```
> ./main.go:29:6: declared and not used: x
> ./main.go:29:14: cannot use "hello" (untyped string constant) as int value in variable declaration
> ```

Read the second message first: a string cannot go into an `int` box. This is the same mistake TypeScript reports. The difference is what happens next. With TypeScript's default settings the JavaScript files are still written and can be run (the option `noEmitOnError` is `false` by default, says the TypeScript reference; not re-tested here). Here no binary is made at all, so there is nothing to run. Comment the line out again.

> **Try it (Experiment 3):** uncomment line 35 (`lesson-01/agent-1/main.go:35`) and run `go run .`. Expected:
> ```
> ./main.go:35:2: declared and not used: unused
> ```

This one surprises almost everyone coming from JavaScript. A variable that is created inside a function and never read is not a warning, it is an error. You also saw it as the first message of Experiment 1. The same rule exists for imports: a test file that imported `os` without using it failed with `"os" imported and not used`.

It feels annoying for the first hour. The idea behind it is that an unused variable is very often a real bug (you computed something and then forgot to use it), so Go makes you decide right now.

Now compare with lines 23-24 of main.js (`lesson-01/agent-1/main.js:23-24`): `let x = "hello"; x = 42;` and nobody ever reads `x`. Node ran it without a word.

Every message has the same shape: `file:line:column: what is wrong`. The inspector always tells you which room.

Takeaway: in Go, a whole group of mistakes moves from "found in production" to "found before the program exists".

**Gloss**

- **inspector** — *an official who checks that rules are followed*. *Here*: the compiler, checking the whole program before it creates the binary.
- **compile-time vs run-time** — *"while translating" vs "while running"*. *Here*: a compile-time error stops the build; a run-time error happens later, in the started program.
- **in production** — *in the factory's real operation*. *Here*: on the real servers, with real users.

### 7. Build it, look inside

`lesson-01/agent-1/main.go:7`

So far Go built the program in a hidden folder and threw it away. Now build it for real and open the camping van from the intro, to see what is packed inside.

> **Try it:**
> ```
> go build -o stats .
> ./stats
> ls -lh stats
> file stats
> ldd stats
> ```

`go build -o stats .` compiles the package in this folder and writes the result to a file named `stats`. `./stats` prints the same five lines as before. From now on you can delete `main.go` and it still runs.

On this machine `ls -lh` showed **2.3M** (2364399 bytes). That is a lot for 36 lines, and the next commands explain why.

`file stats` printed: `ELF 64-bit LSB executable, x86-64, version 1 (SYSV), statically linked, ... with debug_info, not stripped`. ELF is Linux's format for programs. **Statically linked** means everything the program needs is inside this one file.

`ldd` lists the shared system libraries a program must find on the machine at start. For `stats` it printed `not a dynamic executable`: there are none. Run `ldd $(which node)` to compare: the `node` program here (95M) lists several, among them `libstdc++.so.6`, `libm.so.6` and `libc.so.6`.

Now prove that the runtime is inside:

```
go tool nm stats | grep -E ' (main\.main|runtime\.main|runtime\.gcStart|runtime\.schedule)$'
```

`go tool nm` lists the named pieces of code in a binary. It printed four lines here: `main.main` (your function on line 7 (`lesson-01/agent-1/main.go:7`)), `runtime.main`, `runtime.gcStart` (starts a garbage collection) and `runtime.schedule` (in Go's source: "One round of scheduler: find a runnable goroutine and execute it"). Of the 2526 names in the file, 1604 belong to `runtime.`.

And your own function is there as CPU instructions. `go tool objdump -s '^main\.main$' stats | head` prints lines such as `main.go:7  0x49b740  4c8da424f0feffff  LEAQ 0xfffffef0(SP), R12`: x86-64 instructions, each marked with the line of `main.go` it came from.

So who calls your `main`? Not the operating system directly. The runtime starts first, prepares itself, and then `runtime.main` calls `main.main` (in Go's source, `src/runtime/proc.go`: `fn := main_main` then `fn()`).

That explains the size. A program with a completely empty `main` was already 1.9M here. The runtime is the fixed luggage; your code and `fmt` added the rest.

One honest limit: "statically linked" is true for this program, not for every Go program. A test program that imports `net/http` came out as `dynamically linked` to `libc.so.6` on this machine, and static again when built with `CGO_ENABLED=0`. You will meet that when you build servers.

The folder has a `.gitignore` with `stats` in it, so the binary is not committed.

**Gloss**

- **statically linked** — *"static" = fixed, not moving*. *Here*: all needed code was copied into the file at build time; nothing is looked up on the machine at start.
- **shared library** — *a book many people borrow instead of each owning a copy*. *Here*: a file of common code (`libc.so.6`) that many programs load when they start.
- **symbol** — *a sign that stands for something*. *Here*: a name inside a binary (`main.main`) that points to a piece of code.
- **ELF** — *"Executable and Linkable Format"*. *Here*: the file format Linux uses for programs.
- **luggage** — *the bags you carry on a trip*. *Here*: the part of the file that every Go binary carries, whatever your code does.
- **goroutine** — *a made-up word, from "Go" + "coroutine"*. *Here*: Go's lightweight unit of running code. You only need the name today; lessons 7+ are about it.

### 8. Startup race: binary vs Node

`lesson-01/agent-1/main.js:1-20`

You now have two versions of the same program: a 2.3M binary, and `main.js` (`lesson-01/agent-1/main.js:1-25`) plus the `node` program. Time for a small race. Think of two cooks: one has the meal ready in a box, the other must first unpack the kitchen, then read the recipe, then cook.

Starting a program once is too fast to measure by eye, so start each one 20 times:

> **Try it** (works in zsh and bash):
> ```
> time (for i in $(seq 20); do ./stats > /dev/null; done)
> time (for i in $(seq 20); do node main.js > /dev/null; done)
> ```

`> /dev/null` throws the output away, so you measure the program and not the terminal. Look at the `total` (zsh) or `real` (bash) number.

Results on this machine, several rounds of 20 starts:

| Program | 20 starts took | One start, roughly |
|---|---|---|
| `./stats` | 0.03 to 0.07 s | 2 to 4 ms |
| `node main.js` | 0.70 to 0.79 s | 35 to 40 ms |
| `node` with an empty file | 0.65 to 0.72 s | 32 to 36 ms |

So on this machine the Go binary starts roughly 10 to 20 times faster.

The third row is the interesting one. An empty JavaScript file costs almost the same as our 25 lines. So the time is not spent on **your** code. It is what `node` needs to get itself ready before the first line of your file runs. This measurement does not show which part of that preparation is the expensive one, so this lesson does not claim it.

The Go binary has preparation too: the runtime sets itself up before calling `main`, as you saw in the last step. It is simply much less work, and no source code has to be read and translated at start, because that was done by `go build`.

Be fair to Go's own cost as well. The translation time did not disappear, it moved to your desk. On this machine, `go build` after a small edit took about 0.28 s (one measurement), and `go run .` took about 0.08 s when nothing had changed (Go keeps finished compile work in a cache folder, `go env GOCACHE`).

What this race does **not** tell you: anything about speed after startup. This program does a few divisions and exits. Whether Go is faster for long-running work, many requests, or many CPU cores is a different question with its own measurements, in later lessons.

**Gloss**

- **race** — *a competition to see who is fastest*. *Here*: just a timing comparison of two programs. (Not a "race condition", a different term you'll meet later.)
- **startup time** — *the time to get going*. *Here*: from launching the program until your first line of code runs.
- **cache** — *a hidden store of things for later (from French "cacher", to hide)*. *Here*: a folder where Go keeps already-compiled pieces so it need not compile them again.
- **/dev/null** — *a special Linux file that swallows everything written to it*. *Here*: a way to discard the output.

### 9. When Go matters, when not

`lesson-01/agent-1/main.js:22-25`

You measured three things in this lesson. This step turns them into the first honest verdict of the course. Think of choosing between a bicycle and a van: neither is "better", it depends on what you carry and how far.

Only what this lesson showed counts here. Nothing about concurrency, CPU cores or requests per second yet: those come from lesson 7 on, with their own measurements.

**1. Startup: about 3 ms vs about 37 ms (on this machine).**
It matters when a program starts very often or must answer right after starting: command-line tools, scripts called in a loop, short jobs that start, do one thing and exit. By simple multiplication, 1000 calls would be about 3 s against about 37 s.
It does not matter for a server that starts once and runs for weeks. Nobody feels 35 ms once per deploy.

**2. One file to deploy.**
`stats` is one 2.3M file with no shared libraries to find (`ldd`: "not a dynamic executable"). The Node version needs `main.js` plus a `node` installation on the target (95M on this machine), and in real projects `node_modules` too.
It matters when you copy programs to many machines, build small container images, or hand a tool to someone who has nothing installed. And Go can build for another system from here: in a test, `GOOS=darwin GOARCH=arm64 go build` on this Linux machine produced a file that `file` reports as `Mach-O 64-bit arm64 executable` (a Mac program).
It matters little when Node is installed everywhere you deploy anyway.

**3. Mistakes found before the program exists.**
A wrong type, mixed `int` and `float64`, an unused variable: no binary was built. Meanwhile lines 23-25 of main.js (`lesson-01/agent-1/main.js:23-25`) ran the same "mistakes" and printed `1200 10 52`, and `failed` was silently `undefined`, giving `NaN%`.
You already have much of this with TypeScript in strict mode. What Go adds is that the check cannot be skipped, and that numbers, strings and bools are never `undefined` thanks to zero values (pointers can still be `nil`, see lesson 3).
But it is not total safety: the `uint8` wrapped from 255 to 0 without any error, and a wrong `Printf` verb was only caught by `go vet`.

**The price you paid.**
- A compile step between editing and running (small here: about 0.08 to 0.28 s).
- More to write and to think about: every conversion by hand (`float64(totalMs)`), choosing number sizes, `package main` and `func main`.
- Less forgiveness while exploring: you cannot leave an unused variable around "for a moment".

**Verdict for lesson 1.** For a quick script that you write once and run on your own machine, Node is less work and the differences above bring you little. Go starts to pay off when the program is started often, is shipped to machines you don't control, or must keep running correctly for a long time with data whose types you want fixed. For backend services and data pipelines, the stronger reasons are still ahead, and this course will measure them before claiming them.

**Gloss**

- **pay off** — *to give back more than it cost*. *Here*: the extra effort of Go being worth it.
- **container image** — *a packed box holding a program and everything it needs*. *Here*: what Docker runs; a single static binary makes it very small.
- **strict mode (TypeScript)** — *the setting that turns on all type checks*. *Here*: `"strict": true` in `tsconfig.json`.
- **forgiveness** — *not punishing a mistake*. *Here*: how much sloppy code a language lets you run.

### 10. Summary & Key Takeaways

`lesson-01/agent-1/main.go:1-36`

That was a lot for a first lesson. Here is everything on one page.

**What you learned**

- **Toolchain.** `go mod init <name>` creates `go.mod` (`lesson-01/agent-1/go.mod:1-3`) (your `package.json`). `go run .` compiles to a temporary folder and runs. `go build -o stats .` writes the binary you deploy.
- **Compiled, not interpreted.** Node ships source and translates it during the run (Ignition interprets bytecode, TurboFan compiles hot functions). Go translates everything before the run, so the binary already holds CPU instructions.
- **The binary carries the Go runtime.** `go tool nm` showed `runtime.schedule` and `runtime.gcStart` next to your `main.main`. The runtime starts first, then calls your `main` (`lesson-01/agent-1/main.go:7`). An empty program is already 1.9M here; ours is 2.3M.
- **Static.** `file`: "statically linked". `ldd`: "not a dynamic executable". True for this program; programs using `net/http` may link to `libc` unless built with `CGO_ENABLED=0`.
- **Variables.** `var name type = value`, or `name := value` inside functions (lines 8-14 (`lesson-01/agent-1/main.go:8-14`)). `const` needs a value known at compile time.
- **Zero values.** No `undefined`: numbers start at `0`, strings at `""`, bools at `false`. (Pointers and some other types start at `nil`: lesson 3.)
- **Many number types, no silent conversion.** `int / int` gives an `int` (`45`). Convert by hand with `float64(x)` (line 18 (`lesson-01/agent-1/main.go:18`)). A `uint8` wraps from 255 to 0 silently.
- **Printing.** `fmt.Println` is `console.log`. `fmt.Printf` uses verbs: `%d`, `%s`, `%q`, `%.2f`, `%v`, `%T`, `%%`, and needs its own `\n` (lines 21-26 (`lesson-01/agent-1/main.go:21-26`)).
- **A strict compiler.** Wrong types, mixed types, unused variables and unused imports stop the build.

**Key terms**

- **binary / executable** — the file of CPU instructions that `go build` makes.
- **module** — a folder with a `go.mod`; a Go project.
- **package** — the `.go` files of one folder; `package main` + `func main()` make a program.
- **Go runtime** — Go's helper code inside every binary (scheduler, garbage collector).
- **statically linked** — everything needed is inside the file.
- **zero value** — the default a variable gets without a value.
- **conversion** — `float64(x)`: an explicit change of type.
- **verb** — a `%` code in a `Printf` format.
- **`go vet`** — a checker for likely mistakes the compiler allows.

**Measured on this machine**

| | Go | Node |
|---|---|---|
| one start | about 2 to 4 ms | about 35 to 40 ms |
| what you ship | one 2.3M file | `main.js` + a Node installation |
| `255 + 1` in the retries counter | `0` (`uint8`) | `256` |
| a variable without a value | `0`, `""`, `false` | `undefined` |

**The main takeaway**

Go moves work from "while the program runs" to "before it runs": the translation to CPU instructions, the type checks, even the decision what an empty variable contains. You pay with a compile step and more explicit code. You get a single file that starts in a few milliseconds and a whole class of mistakes that cannot reach a running program.

**Gloss**

- **takeaway** — *food you carry home from a restaurant*. *Here*: the one idea to carry home from the lesson.
- **class (of mistakes)** — *a group of things of the same kind*. *Here*: all bugs of one sort, such as "wrong type in a variable".
