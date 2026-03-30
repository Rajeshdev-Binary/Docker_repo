package main

import (
    "fmt"
    "net/http"
    "strconv"
)

func calculatorHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method == "GET" {
        // Simple HTML form
        fmt.Fprintf(w, `
        <html>
        <body>
            <h2>Go Calculator</h2>
            <form method="POST">
                <input type="number" name="a" placeholder="Enter first number" required>
                <input type="number" name="b" placeholder="Enter second number" required>
                <select name="op">
                    <option value="add">+</option>
                    <option value="sub">-</option>
                    <option value="mul">*</option>
                    <option value="div">/</option>
                </select>
                <button type="submit">Calculate</button>
            </form>
        </body>
        </html>
        `)
    } else if r.Method == "POST" {
        r.ParseForm()
        a, _ := strconv.Atoi(r.FormValue("a"))
        b, _ := strconv.Atoi(r.FormValue("b"))
        op := r.FormValue("op")

        var result int
        switch op {
        case "add":
            result = a + b
        case "sub":
            result = a - b
        case "mul":
            result = a * b
        case "div":
            if b != 0 {
                result = a / b
            } else {
                fmt.Fprintf(w, "Error: Division by zero")
                return
            }
        }

        fmt.Fprintf(w, "Result: %d", result)
    }
}

func main() {
    http.HandleFunc("/", calculatorHandler)
    fmt.Println("Server running at http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
