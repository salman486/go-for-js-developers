# Challenge: a byte-size table

Build a command line tool that prints file sizes as a neat table.

`main.go` has a list of sizes in bytes. Print each one in B, KB, MB or GB, and a total at the end:

```
NAME              BYTES       SIZE
favicon.ico         512   512.00 B
app.js            20480   20.00 KB
photo.jpg       3145728    3.00 MB
backup.tar   5368709120    5.00 GB
TOTAL        5371875840    5.00 GB
```

## Rules

- 1 KB is 1024 bytes, 1 MB is 1024 KB, 1 GB is 1024 MB.
- Always two decimals. From 1024 GB up, stay in GB.
- Write `formatSize` first, then the table in `main`.
- Use `const`, `:=`, a `var` that starts at its zero value, and a `float64(...)` conversion.

## Check it

```
go test .
go run .
```

The tests check `formatSize`. Compare the table with the one above yourself.

## Then

Run `go build -o bytesize .`, look at the size of the file, and compare its start time with a small Node script, as in part 15 of the video.

<details>
<summary>Hint: aligned columns</summary>

A number in a verb sets the width: `%10d` puts a whole number on the right of 10 places, `%-10s` puts a string on the left.

</details>
