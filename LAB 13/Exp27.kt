class Student(
    private var rollNo: Int,
    private var name: String,
    private var course: String,
    private var percentage: Double
) {
    fun updateDetails() {
        print("Enter roll number: ")
        rollNo = readln().toInt()

        print("Enter name: ")
        name = readln()

        print("Enter course: ")
        course = readln()

        print("Enter percentage: ")
        percentage = readln().toDouble()
    }

    fun displayDetails() {
        println("--------------------------------")
        println("Roll Number : $rollNo")
        println("Name        : $name")
        println("Course      : $course")
        println("Percentage  : $percentage%")
        println("--------------------------------")
    }
}

fun main() {
    println("Student 1")
    val student1 = Student(101, "Aarav", "B.Tech", 82.5)
    student1.updateDetails()
    student1.displayDetails()

    println("\nStudent 2")
    val student2 = Student(102, "Meera", "BCA", 78.0)
    student2.updateDetails()
    student2.displayDetails()
}
