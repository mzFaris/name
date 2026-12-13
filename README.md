# name

A small Go CLI that generates a random name using the
[Behind the Name](https://www.behindthename.com/random/) random name generator.

## Requirements

- Go 1.27 or newer

## Build

```sh
go build -o name .
```

## Usage

```sh
./name        # any gender
./name -g m   # masculine
./name -g f   # feminine
```

The gender option is optional. When omitted, names of both genders are
requested. Values are case-insensitive.

| Option        | Requested URL parameter |
| ------------- | ----------------------- |
| *(omitted)*   | `gender=both`           |
| `-g m`        | `gender=m`              |
| `-g f`        | `gender=f`              |

The generated name is printed to stdout, one line per invocation:

```sh
$ ./name
Najah
```

## How it works

The program sends a GET request to:

```text
https://www.behindthename.com/random/random.php?gender=<both|m|f>&number=1&sets=1&surname=&all=yes
```

It then extracts the name from the `<div class="random-results">` element in
the returned HTML, strips the markup, and prints the plain text.

## Errors

- An invalid `-g` value prints a usage message and exits with code `2`.
- Network failures or an unexpected response print an error and exit with
  code `1`.
