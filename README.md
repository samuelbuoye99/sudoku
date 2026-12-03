# Sudoku Solver

## Description

This project is a Sudoku solver written in **Go (Golang)**. It solves a standard 9×9 Sudoku puzzle using the **Backtracking Algorithm**.

The program accepts a Sudoku puzzle as nine command-line arguments, solves it while following Sudoku rules, and prints the completed grid.

A valid Sudoku must have exactly one possible solution. Invalid puzzles, incorrect inputs, and puzzles without a unique solution should return `Error`.

## Sudoku Rules

A valid Sudoku must satisfy these three conditions:

- Each row must contain numbers 1–9 without repetition.
- Each column must contain numbers 1–9 without repetition.
- Each 3×3 subgrid must contain numbers 1–9 without repetition.

Empty cells are represented by a dot (`.`).

## Technologies

- **Language:** Go (Golang)
- **Algorithm:** Backtracking
- **Concepts:** Recursion, 2D Arrays, Conditional Statements, and Input Validation.

## Project Structure

```text
sudoku/
├── main.go
├── sudoku.go
├── utils.go
└── README.md
```

## How to Run

### 1. Clone the repository

```bash
git clone <your-repository-url>
```

### 2. Navigate into the project directory

```bash
cd sudoku
```

### 3. Run the program

```bash
go run . ".96.4...1" "1...6...4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7"
```

## Expected Output

```text
3 9 6 2 4 5 7 8 1
1 7 8 3 6 9 5 2 4
5 2 4 8 1 7 3 9 6
2 8 7 9 5 1 6 4 3
9 3 1 4 8 6 2 7 5
4 6 5 7 2 3 9 1 8
7 1 2 6 3 8 4 5 9
6 5 9 1 7 4 8 3 2
8 4 3 5 9 2 1 6 7
```

## Error Handling

The program prints `Error` when:

- The number of arguments is not exactly nine.
- A row does not contain exactly nine characters.
- An invalid character is provided.
- The puzzle contains duplicate numbers in a row, column, or 3×3 subgrid.
- The puzzle has no solution.
- The puzzle has more than one possible solution.

## Algorithm: Backtracking

The solver uses recursion and backtracking to find the solution.

The process follows these steps:

1. Find an empty cell.
2. Try numbers from 1 to 9.
3. Check whether the selected number follows Sudoku rules.
4. If valid, place the number and move to the next empty cell.
5. If the choice leads to a dead end, remove it and try another number.
6. Continue until a valid solution is found.

## Learning Objectives

This project helps develop an understanding of:

- Go programming fundamentals.
- Multidimensional arrays.
- Recursive functions.
- Backtracking algorithms.
- Problem-solving and logical reasoning.
- Input validation and error handling.

## Author

**Your Name**

## License

This project is open-source and available for educational purposes.