# lazyhex

`lazyhex` is a terminal-based hexadecimal viewer written in Go. It reads a
binary file and displays its bytes in 16-byte rows alongside printable ASCII
characters, making it useful for inspecting files during CTF challenges and
other binary analysis work.

## Features

- Displays zero-padded hexadecimal offsets
- Formats file contents in 16-byte rows
- Shows printable ASCII characters alongside each row
- Replaces non-printable ASCII bytes with `.`
- Handles files of any size

## Requirements

- Go 1.25 or newer

## Installation

Clone the repository and build the executable:

```bash
git clone https://github.com/goushalk/lazyhex.git
cd lazyhex
go build -o lazyhex .
```

You can also run the tool directly:

```bash
go run . -f <file>
```

## Usage

Pass the file to inspect with the `-f` flag:

```bash
./lazyhex -f exampleImage/image.jpg
```

For example, `lazyhex` prints output in this format:

```text
Offset    Bytes                                             Ascii
00000000  FF D8 FF E1 09 17 45 78  69 66 00 00 4D 4D 00 2A  |......Exif..MM.*|
00000010  00 00 00 08 00 0D 01 00  00 03 00 00 00 01 13 88  |................|
```

- `Offset` is the byte offset in hexadecimal.
- `Bytes` contains the file data grouped into 16-byte rows.
- `Ascii` contains printable characters; bytes outside the printable ASCII
  range (`0x20`–`0x7e`) are shown as `.`.

If the file cannot be found or read, the tool prints the error and exits with a
non-zero status.

## Development

Run the viewer from the repository root:

```bash
go run . -f <file>
```

Format the Go source:

```bash
gofmt -w .
```
