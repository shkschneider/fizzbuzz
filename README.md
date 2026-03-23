# FizzBuzz

> An API that fizz and buzz in Go

## Exercice

> **Write a simple fizz-buzz REST server**
>
> The original fizz-buzz consists in writing all numbers from 1 to 100 and just replacing all multiples of 3 by "fizz", all multiples of 5 by "buzz" and all multiples or 15 by "fizzbuzz".
> The output would look like this "1,2,fizz,4,buzz,fizz,7,8,..."
>
> Your goal is to implement a web server that will export a REST API endpoint that:
> - accepts five parameters: three integers int1, int2 and limit and two strings str1 and str2
> - returns a list of strings with numbers from 1 to limit where all multiples of int1 are replaced by str1, all multiples of int2 are replaced by str2, all multiples of int1 and int2 are replaced by str1str2
>
> The server needs to be:
> - ready for production
> - easy to maintain by other developers
>
> Bonus: add a statitics endpoints allowing users to know what the most frequent request has been
> - accept no parameter
> - return the parameters corresponding to the most used request, as well as the number of hits for this request

## Stack

- Go 1.26.1
- [echo](https://pkg.go.dev/github.com/labstack/echo/v5)
- [testify/assert](https://pkg.go.dev/github.com/stretchr/testify/assert) + [apitest](https://pkg.go.dev/github.com/steinfletcher/apitest)
- [modernc/sqlite](https://pkg.go.dev/modernc.org/sqlite) pure Go

## Test & Run

```
go test ./...

HOST= PORT=8080 go run .
```

## Architecture

> main
>      > front
>              > back
>              > stats

- main: wires things
- core: utilities
- front:
    - app
    - echo: web server
    - APIs:
        - ping: debug only
        - fizzbuzz
        - stats
- back:
    - handler: validates and streams into channel
    - fizzbuzz: processes fizz-or-buzz at index
- stats: sqlite by default, fallsback to memory
    - memory
    - sqlite

### Plus

- separation of concerns
- hidden implementations

### Meh

- conventions and naming things
- testing

### Minus

- i struggled on deciding how to modularize
- core.Debug / core.Logger / core.Test()
