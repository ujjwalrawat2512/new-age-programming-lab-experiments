# New Age Programming Lab Experiments

This repository contains programming lab exercises grouped by lab number. Depending on the exercise, folders include source code, tests, and supporting PDF, DOCX, or ZIP files.

## Labs

| Folder | Language | Topics |
| --- | --- | --- |
| `LAB 1` | Go | Language fundamentals, hardcoded and interactive calculators, input validation |
| `LAB 2` | Go | Collection operations with slices and maps; reusable string and math functions |
| `LAB 3` | Go | Pointers, structs, and methods |
| `LAB 4` | Go | Goroutines and channels; error handling and unit tests |
| `LAB 6` | F# | Marks division, string processing, and prime checking |
| `LAB 7` | F# | Script-based lab exercises |
| `LAB 8` | F# | OOP polymorphism; relational and MongoDB CRUD examples |
| `LAB 10` | Clojure | Immutable data structures and sequence transformations |
| `LAB 11` | Clojure | Java interoperability and exception handling |
| `LAB 13` | Kotlin | Experiments 25–27 |
| `LAB 14` | Kotlin | Lab 14 program |

## Running the programs

Install the runtime or compiler for the language used by the exercise. Go tests are in `*_test.go` files; F# projects include `.fsproj` files, and standalone F# scripts use `.fsx`. Clojure and Kotlin exercises are provided as source files.

The SQLite and MongoDB examples are separate projects. SQLite uses its project dependencies; the MongoDB example connects using `MONGODB_URI` when set, or defaults to `mongodb://localhost:27017`.

## Supporting files

Where provided, the accompanying documents contain the exercise code and output or expected output. Some database examples require a running database service to produce live output.
