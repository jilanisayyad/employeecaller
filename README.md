# employeecaller

A simple Go CLI that fetches employee data from the JSONPlaceholder Users API and displays results in a table.

## Features

- Fetch all employees from `https://jsonplaceholder.typicode.com/users`
- Print results in a terminal table
- Search employees using:
  - interactive fuzzy finder mode
  - exact-match flag filters (`city`, `username`, `email`, `website`)

## Prerequisites

- Go `1.25+`

## Install / Run

From the repository root:

```bash
go run ./cmd/employeecaller
```

## Commands

### Show help

```bash
go run ./cmd/employeecaller --help
```

### Get all employees

```bash
go run ./cmd/employeecaller get
```

### Search employees (interactive mode)

Interactive mode is enabled by default for `search`.

```bash
go run ./cmd/employeecaller search
```

### Search employees (flag-based filtering)

To use flag filters, disable interactive mode:

```bash
go run ./cmd/employeecaller search --interactive=false --city='South Christy'
go run ./cmd/employeecaller search --interactive=false --username='Bret'
go run ./cmd/employeecaller search --interactive=false --email='Sincere@april.biz'
go run ./cmd/employeecaller search --interactive=false --website='hildegard.org'
```

You can combine multiple filters:

```bash
go run ./cmd/employeecaller search --interactive=false --city='South Christy' --website='anastasia.net'
```

## Available search flags

- `--city string`
- `--username string`
- `--email string`
- `--website string`
- `--interactive` (default: `true`)

## Project layout

```text
cmd/
	employeecaller/
		root.go
```
