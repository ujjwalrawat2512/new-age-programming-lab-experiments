fun createProfile(name: String, role: String = "Developer", experience: Int = 1): String {
    return "$name | Role: $role | Experience: $experience years"
}

fun printDetails(name: String, dept: String, salary: Double) {
    println("Name: $name, Department: $dept, Salary: $salary")
}

fun printNumbers(vararg numbers: Int) {
    print("Vararg values: ")
    numbers.forEach { number -> print("$number ") }
    println()
}

fun applyToList(values: List<Int>, operation: (Int) -> Int): List<Int> {
    return values.map(operation)
}

fun main() {
    println("1. Default Parameters")
    println(createProfile("Aarav"))
    println(createProfile("Meera", "Designer", 4))

    println("\n2. Named Arguments")
    printDetails(salary = 75000.0, dept = "IT", name = "Rohan")

    println("\n3. Vararg Parameters")
    printNumbers(10, 20, 30, 40)

    println("\n4. Higher-Order Function")
    val numbers = listOf(1, 2, 3, 4, 5)
    val squares = applyToList(numbers) { value -> value * value }
    println("Original: $numbers")
    println("Squares: $squares")
}
