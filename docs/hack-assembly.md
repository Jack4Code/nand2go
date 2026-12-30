# Hack assembly

A refresher on the assembly language of the Hack computer. Read "The short
version" first. If that is enough to jog your memory, skip to the tables.

## The short version

Hack assembly has two instructions. `@n` puts a number in the `A` register.
Everything else calculates something, stores it, and maybe jumps.

The pattern for almost every line you write is **point, then act**:

```
@5        // point at memory slot 5
D=M       // D = what is in slot 5
```

This program does `RAM[2] = RAM[0] + RAM[1]`:

```
@R0
D=M       // D = RAM[0]
@R1
D=D+M     // D = RAM[0] + RAM[1]
@R2
M=D       // RAM[2] = D
```

## The machine

Everything is a **word**: exactly 16 bits. As a signed number, a word runs from
-32768 to 32767. Going past either end wraps around.

| Name | What it is |
|---|---|
| `D` | a register in the CPU, for data |
| `A` | a register in the CPU, for a number or an address |
| `M` | not a separate register: it means `RAM[A]`, the memory slot `A` points at |
| `PC` | the program counter: the number of the current instruction. Only jumps and reset change its course |

There are two separate memories, each with its own addresses starting at 0:

- **ROM** holds the program, one instruction per address.
- **RAM** holds the data, one word per address:

| Address | What is there |
|---|---|
| 0 to 15 | ordinary memory, with the names `R0` to `R15` |
| 16 to 16383 | ordinary memory; variables are placed from 16 up |
| 16384 to 24575 | the screen: 1 bit per pixel, 1 is black |
| 24576 | the keyboard: the code of the key held down, or 0 |
| above 24576 | nothing |

The screen is 512 pixels wide and 256 high. Each row is 32 words.

## The language

### The two instructions

| Form | What it does |
|---|---|
| `@n` | `A` = n, where n is 0 to 32767. `M` now means `RAM[n]` |
| `dest=comp;jump` | calculate `comp`, store it in `dest`, maybe jump. `dest` and `jump` are optional |

n stops at 32767 because an `@` instruction is 16 bits, and one of them marks it
as an `@` instruction. That leaves 15 bits for the number.

The number can be used in three ways, and `A` does not know which you mean:

| You want | You write |
|---|---|
| the number itself | `@5` then `D=A` |
| a memory slot | `@5` then `D=M` or `M=D` |
| an instruction to jump to | `@5` then `0;JMP` |

### comp: what to calculate

These 28 are the only calculations there are. Spell them exactly as shown, with `D`
first when adding, and-ing and or-ing: the course's emulator accepts `D+M` but refuses
to load `M+D`.

| Kind | Using `D` or `A` | Using `M` |
|---|---|---|
| constants | `0` `1` `-1` | |
| a value | `D` `A` | `M` |
| flip the bits | `!D` `!A` | `!M` |
| negate | `-D` `-A` | `-M` |
| add 1 | `D+1` `A+1` | `M+1` |
| subtract 1 | `D-1` `A-1` | `M-1` |
| add | `D+A` | `D+M` |
| subtract | `D-A` `A-D` | `D-M` `M-D` |
| and | `D&A` | `D&M` |
| or | `D\|A` | `D\|M` |

### dest: where to store it

| One place | Two places | All three | Nowhere |
|---|---|---|---|
| `D` `A` `M` | `MD` `AM` `AD` | `AMD` | leave out `dest=` |

Some tools spell `MD` and `AMD` as `DM` and `ADM`.

### jump: where to go next

The result of `comp` is compared with 0. If the test is true, the next
instruction is the one numbered `A`. If not, it is the next line.

| Jump | Goes if the result is |
|---|---|
| `JGT` | above 0 |
| `JEQ` | equal to 0 |
| `JGE` | 0 or above |
| `JLT` | below 0 |
| `JNE` | not 0 |
| `JLE` | 0 or below |
| `JMP` | anything: always goes |

### Names

The CPU never sees these. The assembler replaces them with numbers.

| Written | Meaning |
|---|---|
| `@R0` to `@R15` | addresses 0 to 15 |
| `@SCREEN` | 16384 |
| `@KBD` | 24576 |
| `@SP` `@LCL` `@ARG` `@THIS` `@THAT` | addresses 0 to 4, used by the VM translator |
| `(LOOP)` | a label: gives the next instruction the name `LOOP`. Not an instruction itself |
| `@LOOP` | the number of that instruction |
| `@count`, or any other new name | a variable: its own slot, from address 16 up |
| `// text` | a comment |

Some of these names are built in, and some you make up:

- **Built in:** `R0` to `R15`, `SCREEN`, `KBD`, `SP`, `LCL`, `ARG`, `THIS`, `THAT`.
  The assembler already knows their numbers.
- **Made up by you:** every label and every variable. `LOOP`, `DONE`, `SKIP` and
  `END` in this guide are not keywords. `(BANANA)` with `@BANANA` works just as
  well, as long as the two spellings match exactly.

If you write `@DONE` but forget the `(DONE)` line, there is no error. The assembler
takes `DONE` for a new variable, and the jump goes to the wrong place.

## Patterns

**Put a number in memory:** `RAM[5] = 12`

```
@12
D=A
@5
M=D
```

**Add 1 to a slot:** `RAM[0] = RAM[0] + 1`

```
@R0
M=M+1
```

**If:** `if RAM[0] == 0 { RAM[1] = 1 }`. Jump *over* the body when the test is
false, so the jump is the opposite of the `if`.

```
@R0
D=M
@SKIP
D;JNE     // not 0, so skip the body
@R1
M=1
(SKIP)
```

**Loop:** `while RAM[0] > 0 { RAM[0] = RAM[0] - 1 }`

```
(LOOP)
@R0
D=M
@DONE
D;JLE     // finished
@R0
M=M-1
@LOOP
0;JMP     // go around again
(DONE)
```

**Pointer:** `RAM[RAM[0]] = -1`. The slot holds the address of another slot.

```
@R0
A=M       // point at the slot whose number is in RAM[0]
M=-1
```

**Stop:** the CPU never stops by itself. Without this, it runs on into whatever
follows the program.

```
(END)
@END
0;JMP
```

## Mistakes everyone makes

- **`D=5` does not exist.** Only 0, 1 and -1 can be written directly. Use `@5`
  then `D=A`.
- **`D=A` or `D=M`?** After `@5`, `D=A` gives the number 5, and `D=M` gives what
  is in slot 5. This is the most common bug.
- **Every `@` changes what `M` means.** If you need a value after the next `@`,
  put it in `D` first.
- **A jump uses `A` too.** It needs its own `@LABEL` on the line before.
- **`A+M` does not exist.** One side is always `D`.
- **Variables do not start at 0.** Set them yourself.

## Teaching it

About an hour, in this order. Each step needs only the ones before it.

1. **The three places.** Draw `A` and `D` as two boxes and RAM as a long
   numbered column. Draw an arrow from `A` to a slot: that slot is `M`. Change
   `A` and move the arrow. Do not go on until "`M` is whatever `A` points at"
   is obvious.
2. **Point, then act.** Trace the adding program above by hand, writing down `A`,
   `D` and the slots after every line. Doing this on paper once teaches more
   than reading it five times.
3. **Number or slot?** Compare `@5`, `D=A` with `@5`, `D=M`.
4. **Exercises 1 to 3** below.
5. **Jumps.** Everything so far runs top to bottom. Introduce the program counter
   as a finger on the current line, and a jump as moving the finger. Show `if`,
   then the loop.
6. **Exercises 4 and 5.**
7. **Pointers.** `A=M` is the step that makes it possible to walk through memory,
   and so to draw on the screen.
8. **Exercise 6**, then the two course programs: Mult and Fill.

When they are stuck, ask: "what is in `A` right now?" It finds most bugs.

### Exercises

| # | Write a program for | Try it with | Should give |
|---|---|---|---|
| 1 | `RAM[2] = RAM[0] - RAM[1] + 10` | `RAM[0]` = 7, `RAM[1]` = 2 | `RAM[2]` = 15 |
| 2 | swap `RAM[0]` and `RAM[1]` | 3 and 8 | 8 and 3 |
| 3 | `RAM[1] = RAM[0] * 4`, without a loop | `RAM[0]` = 6 | `RAM[1]` = 24 |
| 4 | `RAM[2]` = the larger of `RAM[0]` and `RAM[1]` | 4 and 9 | `RAM[2]` = 9 |
| 5 | `RAM[1]` = 1 + 2 + ... + `RAM[0]` | `RAM[0]` = 5 | `RAM[1]` = 15 |
| 6 | set the 10 slots from `RAM[100]` to -1 | | `RAM[100]` to `RAM[109]` = -1 |

To run them, use the [CPU Emulator](https://nand2tetris.github.io/web-ide/cpu)
from the course.

## Underneath: the 16 bits

You do not need this to write assembly. You do need it to build the CPU and the
assembler.

`@n` is a 0 followed by n in 15 bits. The other instruction is:

```
1 1 1  a  c c c c c c  d d d  j j j
```

**`a`** picks the second input to the ALU: 0 is `A`, 1 is `M`.

**`c`** is the six control wires of the ALU, in the order `zx nx zy ny f no`.
`D` is the ALU's x, and `A` or `M` is its y.

| comp | c bits | | comp | c bits |
|---|---|---|---|---|
| `0` | 101010 | | `D+1` | 011111 |
| `1` | 111111 | | `A+1` | 110111 |
| `-1` | 111010 | | `D-1` | 001110 |
| `D` | 001100 | | `A-1` | 110010 |
| `A` | 110000 | | `D+A` | 000010 |
| `!D` | 001101 | | `D-A` | 010011 |
| `!A` | 110001 | | `A-D` | 000111 |
| `-D` | 001111 | | `D&A` | 000000 |
| `-A` | 110011 | | `D\|A` | 010101 |

For `M` in place of `A`, the c bits are the same and `a` is 1.

**`d`** is one bit each for `A`, `D` and `M`, in that order. So `D=` is 010 and
`AMD=` is 111.

**`j`** is one bit each for "below 0", "equal to 0" and "above 0", in that order.
So `JEQ` is 010, `JNE` is 101 and `JMP` is 111.

For example, `D=D+M` is `1111000010010000`: a = 1, c = 000010, d = 010, j = 000.
