#!/bin/sh

n="$1"

# test file
cat > "test_${n}.go" <<EOF
package main

import "fmt"

func Test${n}() {
    println("SOLUCION ${n}:")

    str := "Juan Manuel"
    s := solution${n}(str)

    fmt.Printf("%v \\n", s)
}
EOF

# solution file
cat > "solution_${n}.go" <<EOF
package main

func solution${s}(s string) string {
    // TODO: implementar
    return s
}
EOF

echo "Archivos test_${n}.go y solution_${n}.go creados."

