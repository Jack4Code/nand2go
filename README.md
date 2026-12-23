# nand2go

A Hack computer in Go, built up from NAND gates and D flip-flops, following
*The Elements of Computing Systems* by Noam Nisan and Shimon Schocken.

## Test files

The chips are tested against the test vectors from
[nand2tetris.org](https://www.nand2tetris.org), which are the work of the
course authors and [licensed by them](https://www.nand2tetris.org/license).
They are not included in this repo. To run the chip tests, download the
software package from the [course site](https://www.nand2tetris.org/software),
extract it, and copy its test files into `testdata/`:

```sh
repo=$PWD
cd /path/to/nand2tetris/projects
find . \( -name '*.cmp' -o -name '*.tst' \) -exec cp --parents {} "$repo/testdata/" \;
```

(`cp --parents` needs GNU cp.) Without these files, the chip tests are skipped.

## Rules for `hw/`

`Nand` and `DFF` are the only primitives. `go test ./lint` fails if any other
code under `hw/` uses an operator or a branch on a signal.
