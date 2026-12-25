# Lesson 1: Hello Go, a compiled binary vs a JS engine

One small program, written in JavaScript and in Go. The outputs are different, and the lesson explains why.

## See the difference (part 1)

```
cd agent-1
go run .
node main.js
cd ..
```

## Build it yourself (from part 5)

Run this in the `lesson-01` folder:

```
mkdir hello-go && cp agent-1/main.go hello-go && cd hello-go
go run .                 # fails: there is no go.mod yet
go mod init hello-go
go run .                 # works
```

Then change `main.go` as the video does. The three experiments are at the end of the file.

## Build the binary (part 13)

```
go build -o stats .
./stats
ls -lh stats
file stats
```

The video was recorded on Linux. To list the shared libraries, use `ldd stats` on Linux and `otool -L stats` on macOS. On macOS the output of `file`, the libraries and the file size are different from the video.

## The startup race (part 15)

Still in `hello-go`, in zsh or bash:

```
time (for i in $(seq 20); do ./stats > /dev/null; done)
time (for i in $(seq 20); do node ../agent-1/main.js > /dev/null; done)
```

## Your turn

The challenge from the end of the video is in [user-1](user-1).
