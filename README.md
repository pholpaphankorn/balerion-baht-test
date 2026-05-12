# balerion-baht-test

## 🚀 Getting Started

Follow these steps to set up, run, and test the Thai Baht Converter from a fresh clone.

### 1. Environment Setup

Ensure you have **Go 1.20+** installed on your machine.

```bash
go version

```

### 2. Clone and Prepare

Clone the repository and navigate into the project directory. You do **not** need to initialize the module, as the `go.mod` file is already included.

```bash
git clone https://github.com/pholpaphankorn/balerion-baht-test
cd balerion-baht-test

```

### 3. Install Dependencies

Download the required external packages (`shopspring/decimal` and the Thai Baht conversion library - `anuchito/bahttext`).

```bash
go mod tidy

```

*Note: This command syncs your local cache with the dependencies listed in `go.mod`.*

### 4. Run the Application

Execute the program to see the conversion examples in the terminal.

```bash
go run .

```

### 5. Execute Unit Tests

To verify the logic and ensure no regressions, run the test suite:

```bash
# Run all tests with detailed output
go test -v ./...

```

---

## 🛠 Project Cheat Sheet

| Command | Purpose |
| --- | --- |
| `go mod tidy` | Cleans up unused dependencies and adds missing ones. |
| `go run .` | Compiles and runs the `main` package in the current directory. |
| `go test ./...` | Runs all tests in the current project and subdirectories. |
| `go build -o converter` | Compiles the code into an executable named `converter`. |

---
