fun main() {
    // 1. Print Hello World
    println("Hello Kotlin!!!")

    // 2. Compute employee bonus using when
    val salary = 50000.0
    val deptCode = "IT"
    val experience = 7

    val bonusRate = when {
        deptCode == "IT" && experience > 5 -> 0.20
        deptCode == "HR" && experience > 3 -> 0.15
        deptCode == "FINANCE" && experience > 4 -> 0.12
        else -> 0.10
    }

    val bonusAmount = salary * bonusRate
    println("Department: $deptCode")
    println("Experience: $experience years")
    println("Bonus rate: ${bonusRate * 100}%")
    println("Bonus amount: $bonusAmount")

    // 3. Read an integer and calculate the average of its digits
    print("Enter an integer: ")
    val number = readlnOrNull()?.toIntOrNull()

    if (number == null) {
        println("Invalid integer")
    } else {
        var remaining = kotlin.math.abs(number)
        var digitSum = 0
        var digitCount = 0

        if (remaining == 0) {
            digitSum = 0
            digitCount = 1
        } else {
            while (remaining > 0) {
                digitSum += remaining % 10
                digitCount++
                remaining /= 10
            }
        }

        val average = digitSum.toDouble() / digitCount
        println("Digit sum: $digitSum")
        println("Digit count: $digitCount")
        println("Average of digits: $average")
    }
}
